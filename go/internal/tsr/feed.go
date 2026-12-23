package tsr

// The realtime feed: Taskosaur's Socket.IO 4 namespace /events (backend/src/gateway/events.gateway.ts), spoken by
// hand over one WebSocket. Only the few packets the feed needs: Engine.IO open, ping and pong, close; Socket.IO
// namespace connect (with the token in auth), connect error, disconnect and events. Orca's rules
// (src/main/taskosaur/taskosaur-realtime-feed.ts): WebSocket transport only, a reconnect delay from 2 s rising to 60 s,
// everything counts as changed on every connect, one log line per state change, never the token in a log or an error.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/coder/websocket"
)

const (
	FeedNamespace    = "/events"
	feedPath         = "/socket.io/"
	feedEIOKey       = "EIO"
	feedEIOVersion   = "4"
	feedTransportKey = "transport"
	feedTransport    = "websocket"
	feedReadLimit    = 1 << 20

	// Engine.IO packet types (the first character of a text frame)
	eioOpen    = '0'
	eioClose   = '1'
	eioPing    = '2'
	eioPong    = "3"
	eioMessage = '4'
	// Socket.IO packet types (the character after the Engine.IO message type)
	sioConnect      = '0'
	sioDisconnect   = '1'
	sioEvent        = '2'
	sioConnectError = '4'

	// Socket.IO events (backend/src/gateway/realtime.constants.ts)
	FeedEventConnected    = "connected"
	FeedEventJoinOrg      = "join:organization"
	FeedEventTasksChanged = "tasks:changed"
	FeedEventError        = "error"
	feedOrgField          = "organizationId"
	feedStateConnected    = "connected"
	feedTokenField        = "token"

	FeedMinDelay = 2 * time.Second
	FeedMaxDelay = 60 * time.Second
	// feedPingGrace is added to the server's ping interval and timeout before a silent connection counts as lost
	feedPingGrace = 5 * time.Second
)

// FeedEvents receives what one organization's feed learns. ids nil in TasksChanged: anything may have changed (more
// than Taskosaur lists, or a reconnect). Calls come from the feed's own goroutine, one at a time.
type FeedEvents interface {
	Connected(org string)
	Disconnected(org string)
	TasksChanged(org string, ids []string)
}

// Feed follows one organization's task changes until its context ends.
type Feed struct {
	url, token, org string
	ev              FeedEvents
	logf            func(format string, args ...any)
	state           string        // the last state logged: one line per change, not per retry
	MinDelay        time.Duration // tests shorten them
	MaxDelay        time.Duration
}

// Feed returns the realtime feed of org on c's Taskosaur, with c's token. logf gets one line per state change.
func (c *Client) Feed(org string, ev FeedEvents, logf func(format string, args ...any)) (*Feed, error) {
	u, err := url.Parse(c.base)
	if err != nil {
		return nil, fmt.Errorf("taskosaur feed: bad base URL")
	}
	switch u.Scheme {
	case "http":
		u.Scheme = "ws"
	case "https":
		u.Scheme = "wss"
	default:
		return nil, fmt.Errorf("taskosaur feed: base URL must be http(s)")
	}
	// the gateway is served on the API's origin, not under /api
	u.Path, u.RawQuery, u.Fragment, u.User = feedPath, url.Values{feedEIOKey: {feedEIOVersion}, feedTransportKey: {feedTransport}}.Encode(), "", nil
	return &Feed{url: u.String(), token: c.token, org: org, ev: ev, logf: logf, MinDelay: FeedMinDelay, MaxDelay: feedMaxDelay()}, nil
}

// Run connects, and reconnects after every loss with a delay that doubles from MinDelay up to MaxDelay (back to
// MinDelay after a connection that reached the organization). It returns when ctx ends.
func (f *Feed) Run(ctx context.Context) {
	delay := f.MinDelay
	for ctx.Err() == nil {
		joined, err := f.session(ctx)
		if joined {
			f.ev.Disconnected(f.org)
			delay = f.MinDelay
		}
		if ctx.Err() != nil {
			return
		}
		f.report("disconnected: " + f.redact(err))
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		delay = min(delay*2, f.MaxDelay)
	}
}

func (f *Feed) report(s string) {
	if s != f.state {
		f.state = s
		f.logf("taskosaur feed %s: %s", f.org, s)
	}
}

// redact is err's text without the token (defence in depth: no error built here carries it).
func (f *Feed) redact(err error) string {
	if err == nil {
		return "closed"
	}
	s := err.Error()
	if f.token != "" {
		s = strings.ReplaceAll(s, f.token, "[token]")
	}
	return s
}

var errFeedClosed = errors.New("server closed the connection")

// session runs one connection; joined: the organization was joined (Connected was reported).
func (f *Feed) session(ctx context.Context) (joined bool, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, f.url, nil)
	if err != nil {
		return false, fmt.Errorf("connect: %v", err)
	}
	defer conn.CloseNow()
	conn.SetReadLimit(feedReadLimit)
	wait := feedMaxDelay() // until the open packet says the server's ping timing
	send := func(s string) error { return conn.Write(ctx, websocket.MessageText, []byte(s)) }
	for {
		rctx, rcancel := context.WithTimeout(ctx, wait)
		_, msg, err := conn.Read(rctx)
		rcancel()
		if err != nil {
			if ctx.Err() == nil && rctx.Err() != nil {
				return joined, errors.New("no ping from the server")
			}
			return joined, errFeedClosed
		}
		p := string(msg)
		if p == "" {
			continue
		}
		switch p[0] {
		case eioOpen:
			var o struct{ PingInterval, PingTimeout int }
			if json.Unmarshal([]byte(p[1:]), &o) == nil && o.PingInterval > 0 {
				wait = time.Duration(o.PingInterval+o.PingTimeout)*time.Millisecond + feedPingGrace
			}
			auth, _ := json.Marshal(map[string]string{feedTokenField: f.token})
			if err := send(string([]byte{eioMessage, sioConnect}) + FeedNamespace + "," + string(auth)); err != nil {
				return joined, errFeedClosed
			}
		case eioPing:
			if err := send(eioPong); err != nil {
				return joined, errFeedClosed
			}
		case eioClose:
			return joined, errFeedClosed
		case eioMessage:
			ok, err := f.packet(p[1:], send, &joined)
			if err != nil || !ok {
				return joined, err
			}
		}
	}
}

// packet handles one Socket.IO packet of the namespace; false: the connection is over.
func (f *Feed) packet(p string, send func(string) error, joined *bool) (bool, error) {
	if p == "" {
		return true, nil
	}
	typ, rest := p[0], p[1:]
	if !strings.HasPrefix(rest, FeedNamespace) {
		return true, nil // another namespace: not ours
	}
	rest = strings.TrimPrefix(strings.TrimPrefix(rest, FeedNamespace), ",")
	switch typ {
	case sioConnect:
		return true, nil // the namespace accepted the auth; Taskosaur then sends its own connected event
	case sioConnectError:
		return false, fmt.Errorf("refused: %s", feedMessage(rest))
	case sioDisconnect:
		return false, errors.New("disconnected by the server")
	case sioEvent:
		var ev []json.RawMessage
		if json.Unmarshal([]byte(rest), &ev) != nil || len(ev) == 0 {
			return true, nil
		}
		var name string
		_ = json.Unmarshal(ev[0], &name)
		var body json.RawMessage
		if len(ev) > 1 {
			body = ev[1]
		}
		switch name {
		case FeedEventConnected: // joining before this event is refused
			join, _ := json.Marshal([]any{FeedEventJoinOrg, map[string]string{feedOrgField: f.org}})
			if err := send(string([]byte{eioMessage, sioEvent}) + FeedNamespace + "," + string(join)); err != nil {
				return false, errFeedClosed
			}
			*joined = true
			f.report(feedStateConnected)
			f.ev.Connected(f.org) // changes made while disconnected reached nobody: all counts as changed
		case FeedEventTasksChanged:
			var c struct {
				OrganizationID string   `json:"organizationId"`
				TaskIDs        []string `json:"taskIds"`
			}
			if json.Unmarshal(body, &c) == nil && (c.OrganizationID == "" || c.OrganizationID == f.org) {
				f.ev.TasksChanged(f.org, c.TaskIDs)
			}
		case FeedEventError:
			return false, fmt.Errorf("refused: %s", feedMessage(string(body)))
		}
	}
	return true, nil
}

// feedMessage is the message field of a refusal, or a fixed word.
func feedMessage(raw string) string {
	var m struct{ Message string }
	if json.Unmarshal([]byte(raw), &m) == nil && m.Message != "" {
		return m.Message
	}
	return "no reason given"
}
