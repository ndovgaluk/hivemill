"""HM-44 Urgent stop: `factory halt` stops every agent and holds the factory (no spawn, no merge, a tick that only stops
and reaps); `factory start` clears it. Every check goes through the real CLI as a subprocess (tests/harness.py)."""
import contextlib
import datetime as dt
import fcntl
import json
import sys
import time
import unittest

from harness import FACTORY, FactoryTestCase

FAST = {"FACTORY_STOP_CONFIRM_S": "0.2"}
HALT_MSG = "the factory is halted by the owner (factory halt); start it again with factory start"
LIVE = (("zz-coder", "coder", "p1"), ("zz-lead", "lead", "p2"), ("zz-boss", "boss", "p3"))


class HaltBase(FactoryTestCase):
    INPROC = True

    def setUp(self):
        super().setUp()
        e = self.env
        e.seed_goal()
        e.seed_team("g-001-a", lead="zz-lead")
        e.seed_task(status="in_progress", team="g-001-a")
        for name, role, pane in LIVE:
            e.seed_agent(name, role, goal=None if role == "boss" else "G-001",
                         team="g-001-a" if role != "boss" else None, task="T-0001" if role == "coder" else None,
                         pane_id=pane)
            e.sql("UPDATE agents SET session_id=? WHERE name=?", (f"sess-{name}", name))
        e.seed_agent("zz-queued", "coder", goal="G-001", team="g-001-a", status="queued")
        self.herdr(*[(n, p) for n, _, p in LIVE])

    def herdr(self, *specs, **extra):
        self.env.set_herdr(
            workspaces=[{"workspace_id": "w1", "label": "w"}],
            panes=[{"pane_id": p, "tab_id": "t1", "workspace_id": "w1"} for _, p in specs],
            agents=[{"name": n, "agent": "claude", "pane_id": p, "agent_status": "idle"} for n, p in specs], **extra)

    def statuses(self):
        return {r["name"]: r["status"] for r in self.env.sql("SELECT name, status FROM agents")}

    def halt(self, code=0, agent=None, reason="smoke"):
        p = self.env.run("halt", "--reason", reason, agent=agent, extra_env=FAST)
        self.assertEqual(p.returncode, code, f"rc={p.returncode}\n{p.stdout}\n{p.stderr}")
        return p

    def halted(self):
        r = self.env.sql("SELECT value FROM config WHERE key='factory_halt'")
        return r[0]["value"] if r else "0"

    def events(self, action):
        return self.env.sql("SELECT * FROM events WHERE entity='factory' AND action=?", (action,))


class HaltTests(HaltBase):
    def test_halt_stops_every_agent_and_sets_the_switch(self):
        p = self.halt()
        st = self.statuses()
        self.assertEqual({n: st[n] for n, _, _ in LIVE}, {"zz-coder": "stopped", "zz-lead": "stopped", "zz-boss": "stopped"})
        self.assertEqual(st["zz-queued"], "cancelled")
        self.assertEqual(self.halted(), "1")
        ev = self.events("halt")
        self.assertEqual([e["detail"] for e in ev], ["smoke"])
        self.assertIn("4 stopped, 0 still closing", p.stdout)

    def test_a_pane_that_does_not_close_is_still_closing_exit_1_and_the_tick_retries(self):
        self.herdr(*[(n, p) for n, _, p in LIVE], pane_close_fail=True)
        p = self.halt(code=1)
        self.assertIn("still closing", p.stdout)
        self.assertIn("still closing; the tick retries them", p.stderr)   # the line the dashboard shows
        self.assertEqual(self.statuses()["zz-coder"], "live")
        self.herdr(*[(n, p) for n, _, p in LIVE], pane_close_fail=False)   # the panes close now (set_herdr merges)
        self.env.sql("UPDATE agents SET stop_attempt_at='2026-01-01T00:00:00+00:00' WHERE status='live'")
        self.ok("tick", extra_env=FAST)
        self.assertEqual({self.statuses()[n] for n, _, _ in LIVE}, {"stopped"})

    def test_halt_and_start_are_refused_to_agents(self):
        for cmd in ("halt", "start"):
            with self.subTest(cmd):
                p = self.env.run(cmd, agent="zz-lead")
                self.assertEqual(p.returncode, 3, p.stderr)
        self.assertEqual(self.halted(), "0")
        self.assertEqual(self.statuses()["zz-coder"], "live")

    def test_only_the_owner_sets_the_switch_through_config(self):
        p = self.env.run("config", "factory_halt", "1", agent="zz-director-x")
        self.assertNotEqual(p.returncode, 0)
        self.assertEqual(self.halted(), "0")


class TickLockHeld(HaltBase):
    """HM-189: a tick or `factory up` in another process holds run/tick.lock."""

    @contextlib.contextmanager
    def held(self, lock, mode):
        with open(self.env.home_dir / "run" / lock, "w") as f:
            fcntl.flock(f, mode | fcntl.LOCK_NB)
            yield

    def tick_running(self):
        return self.held("tick.lock", fcntl.LOCK_EX)

    def test_halt_takes_effect(self):
        with self.tick_running():
            self.halt()
        self.assertEqual(self.halted(), "1")
        self.assertEqual([e["detail"] for e in self.events("halt")], ["smoke"])
        self.assertEqual({self.statuses()[n] for n, _, _ in LIVE}, {"stopped"})

    def test_start_is_refused_and_the_factory_stays_halted(self):
        self.halt()
        with self.tick_running():
            p = self.refused(2, "start")
        self.assertIn("tick running, retry in a minute", p.stderr)
        self.assertEqual(self.halted(), "1")
        self.assertEqual(len(self.events("start")), 0)

    def test_start_is_accepted_once_the_tick_ended(self):
        self.halt()
        with self.tick_running():
            self.refused(2, "start")
        self.ok("start")
        self.assertEqual(self.halted(), "0")
        self.assertTrue(self.env.sql("SELECT 1 FROM agents WHERE role='boss' AND status IN ('queued','starting','live')"))

    def test_start_without_up_needs_no_lock(self):
        self.halt()
        with self.tick_running():
            self.ok("start", "--no-up")
        self.assertEqual(self.halted(), "0")

    def test_tick_and_up_still_skip_with_exit_0(self):
        with self.tick_running():
            for cmd in ("tick", "up"):
                with self.subTest(cmd):
                    self.assertIn("skipping", self.ok(cmd).stdout)

    def test_start_is_refused_while_a_halt_still_stops_agents(self):
        self.halt()
        with self.held("halt.lock", fcntl.LOCK_SH):
            for args in (("start",), ("start", "--no-up")):
                with self.subTest(args):
                    p = self.refused(2, *args)
                    self.assertIn("factory halt is still stopping agents, retry in a minute", p.stderr)
            self.halt()   # a second halt does not wait for the first
        self.assertEqual(self.halted(), "1")
        self.ok("start", "--no-up")

    def test_a_start_clearing_the_halt_at_that_moment_does_not_win(self):
        with self.env.load_factory() as f:
            lock = f.halt_lock

            @contextlib.contextmanager
            def cleared_first(mode):
                self.env.sql("UPDATE config SET value='0' WHERE key='factory_halt'")
                with lock(mode):
                    yield
            f.halt_lock = cleared_first
            f.cmd_halt(f.types.SimpleNamespace(reason="smoke"))
        self.assertEqual(self.halted(), "1")


class StartInFlight(HaltBase):
    """HM-189: a halt set while spawn() is past its first check."""

    def calls_of(self, *verb):
        return [c["argv"] for c in self.env.calls("herdr") if tuple(c["argv"][:2]) == verb]

    def test_halt_while_the_agent_is_placed_starts_no_agent(self):
        hook = f"{sys.executable} {FACTORY} halt --reason smoke"
        self.env.sql("DELETE FROM agents")
        p = self.env.run("spawn", "pm", "--goal", "G-001", "--name", "zz-new", inproc=False,
                         extra_env={**FAST, "FAKE_HERDR_HOOK": hook, "FAKE_HERDR_HOOK_AT": "tab create"})
        self.assertEqual(p.returncode, 3, p.stdout + p.stderr)
        self.assertIn(HALT_MSG, p.stderr)
        self.assertEqual(self.halted(), "1")
        self.assertEqual(self.calls_of("agent", "start"), [])
        self.assertEqual([s for n, s in self.statuses().items() if "zz-new" in n], ["stopped"])

    def test_without_a_halt_the_same_spawn_starts(self):
        self.env.sql("DELETE FROM agents")
        self.ok("spawn", "pm", "--goal", "G-001", "--name", "zz-new", extra_env=FAST)
        self.assertEqual(len(self.calls_of("agent", "start")), 1)

    def test_a_queued_row_claimed_during_the_halt_is_still_closing(self):
        with self.env.load_factory() as f:
            def claimed_first(con, name, by, reason):
                con.execute("UPDATE agents SET status='starting' WHERE name=?", (name,))
                return False
            f.cancel_queued = claimed_first
            with self.assertRaises(SystemExit) as stop:
                f.cmd_halt(f.types.SimpleNamespace(reason="smoke"))
        self.assertEqual(stop.exception.code, 1)
        self.assertEqual(self.statuses()["zz-queued"], "starting")

    def test_a_just_started_hc_agent_not_seen_yet_stays_live_until_the_tick_stops_it(self):
        hc_state = self.env.home / "hc-state.json"
        hc_state.write_text(json.dumps({"agents": []}))
        env = {**FAST, "FAKE_HC_STATE": str(hc_state)}
        started = dt.datetime.now().astimezone().isoformat(timespec="seconds")
        self.env.sql("UPDATE agents SET started=?, spawn_args=? WHERE name='zz-coder'",
                     (started, json.dumps({"host_backend": "hc"})))
        p = self.refused(1, "halt", extra_env=env)
        self.assertIn("zz-coder: still closing: just started", p.stdout)
        self.assertEqual(self.statuses()["zz-coder"], "live")
        hc_state.write_text(json.dumps({"agents": [{"name": "zz-coder", "agent": "claude"}]}))   # it is up now
        self.ok("tick", extra_env=env)
        self.assertEqual(self.statuses()["zz-coder"], "stopped")


    def test_a_just_started_herdr_agent_not_seen_yet_is_stopped_once_it_is_no_longer_young(self):
        self.herdr(*[(n, p) for n, _, p in LIVE if n != "zz-coder"])
        self.started("zz-coder", 0)
        self.assertIn("zz-coder: still closing: just started", self.halt(code=1).stdout)
        self.ok("tick", extra_env=FAST)
        self.assertEqual(self.statuses()["zz-coder"], "live")
        self.started("zz-coder", 181)
        self.ok("tick", extra_env=FAST)
        self.assertEqual(self.statuses()["zz-coder"], "stopped")

    def started(self, name, seconds_ago):
        at = dt.datetime.now().astimezone() - dt.timedelta(seconds=seconds_ago)
        self.env.sql("UPDATE agents SET started=? WHERE name=?", (at.isoformat(timespec="seconds"), name))

    def test_halt_while_a_cursor_agent_is_placed_starts_no_agent(self):
        self.ok("config", "agent_runtimes", "pm=cursor")
        fake = self.env.stub_bin / "agent"
        fake.write_text("#!/bin/sh\necho ok\n")
        fake.chmod(0o755)
        self.env.sql("DELETE FROM agents")
        with self.env.load_factory() as f:
            write = f.spawn_row_write

            def halted_after(con, *a, **kw):
                out = write(con, *a, **kw)
                f._set_halt(con, "1")
                return out
            f.spawn_row_write = halted_after
            with self.assertRaises(SystemExit) as stop:
                f.spawn(f.db(), "pm", "G-001", "g-001-a", name="zz-cursor-pm")
        self.assertEqual(stop.exception.code, 3)
        self.assertEqual(self.calls_of("agent", "start"), [])
        self.assertEqual(self.statuses(), {"zz-cursor-pm": "stopped"})

    def test_a_row_that_goes_live_between_the_two_looks_is_stopped_too(self):
        with self.env.load_factory() as f:
            stop_one = f.halt_stop_one

            def live_meanwhile(con, r, **kw):
                self.env.sql("UPDATE agents SET status='live' WHERE name='zz-late'")
                return stop_one(con, r, **kw)
            self.herdr(*[(n, p) for n, _, p in LIVE], ("zz-late", "p4"))
            self.env.seed_agent("zz-late", "coder", goal="G-001", team="g-001-a", status="ended", pane_id="p4")
            self.env.sql("UPDATE agents SET session_id='sess-zz-late' WHERE name='zz-late'")
            f.halt_stop_one = live_meanwhile
            f.cmd_halt(f.types.SimpleNamespace(reason="smoke"))
        self.assertEqual(self.statuses()["zz-late"], "stopped")

    def test_a_row_its_own_spawn_stopped_meanwhile_is_not_still_closing(self):
        with self.env.load_factory() as f:
            stop_one = f.halt_stop_one

            def stopped_by_spawn(con, r, **kw):
                name, _ = stop_one(con, r, **kw)
                return name, "still closing: just started"
            f.halt_stop_one = stopped_by_spawn
            f.cmd_halt(f.types.SimpleNamespace(reason="smoke"))   # returns: no exit 1

    def test_a_claim_left_by_a_killed_tick_is_cancelled_by_the_halted_tick(self):
        self.halt()
        for age, status in ((0, "starting"), (601, "cancelled")):
            self.env.sql("UPDATE agents SET status='starting', spawn_args=? WHERE name='zz-queued'",
                         (json.dumps({"claimed_at": time.time() - age}),))
            self.ok("tick", extra_env=FAST)
            self.assertEqual(self.statuses()["zz-queued"], status)


class StartDuringStops(HaltBase):
    """HM-189: whoever stops agents for the halt holds run/halt.lock, so `factory start` is refused until it is done."""

    def start_hook(self):
        rc = self.env.home / "start-rc"
        cmd = f"{sys.executable} {FACTORY} start --no-up; echo $? > {rc}"
        return rc, {**FAST, "FAKE_HERDR_HOOK": cmd, "FAKE_HERDR_HOOK_AT": "pane close"}

    def test_factory_halt_holds_the_lock(self):
        rc, env = self.start_hook()
        self.ok("halt", extra_env=env)
        self.assertEqual((rc.read_text().strip(), self.halted()), ("2", "1"))

    def test_the_halted_tick_holds_the_lock(self):
        self.herdr(*[(n, p) for n, _, p in LIVE], pane_close_fail=True)
        self.halt(code=1)
        self.env.sql("UPDATE agents SET stop_attempt_at='2026-01-01T00:00:00+00:00' WHERE status='live'")
        rc, env = self.start_hook()
        self.ok("tick", extra_env=env)
        self.assertEqual((rc.read_text().strip(), self.halted()), ("2", "1"))

    def test_a_halt_cleared_before_the_lock_stops_nobody(self):
        with self.env.load_factory() as f:
            con, lock = f.db(), f.halt_lock

            @contextlib.contextmanager
            def cleared_first(mode):
                f._set_halt(con, "0")
                with lock(mode):
                    yield
            f.halt_lock = cleared_first
            for stops in (lambda: f.halt_tick(con, None), lambda: f.refuse_started_if_halted(con, "zz-coder")):
                f._set_halt(con, "1")
                stops()
        self.assertEqual({self.statuses()[n] for n, _, _ in LIVE}, {"live"})


class HaltMidTick(HaltBase):
    def test_the_running_tick_ends_after_its_current_step(self):
        ran = []
        with self.env.load_factory() as f:
            units = f.TICK_WALK_UNITS[f.TICK_WALK_UNITS.index("herdr_list") + 1:]
            for u in units:
                setattr(f, f"_tick_u_{u}", lambda con, st, u=u: ran.append(u) or (u == "drift" and f._set_halt(con, "1")))
            f.cmd_tick(f.types.SimpleNamespace(), locked=True)
        self.assertEqual(ran[-1], "drift")
        self.assertNotIn("mech_merge", ran)
        self.assertNotIn("dequeue", ran)

    def test_the_last_check_before_a_merge_refuses_while_halted(self):
        with self.env.load_factory() as f:
            con = f.db()
            self.assertIsNone(f.pre_gh_merge_refusal(con, "T-0001", None, check_agent_stop=False))
            f._set_halt(con, "1")
            self.assertEqual(f.pre_gh_merge_refusal(con, "T-0001", None, check_agent_stop=False), HALT_MSG)


class StartWithdrawsTheStops(HaltBase):
    def test_only_the_stops_of_the_halt_are_withdrawn(self):
        self.herdr(*[(n, p) for n, _, p in LIVE], pane_close_fail=True)
        self.env.run("stop", "zz-coder", "--now", "--reason", "owner order", extra_env=FAST)   # stays live: not closed
        self.halt(code=1)
        self.ok("start", "--no-up")
        asked = {r["name"]: r["stop_requested_at"] for r in self.env.sql("SELECT name, stop_requested_at FROM agents")}
        self.assertIsNone(asked["zz-boss"])
        self.assertIsNone(asked["zz-lead"])
        self.assertIsNotNone(asked["zz-coder"])

    def test_the_stop_of_a_closed_pane_with_a_living_process_stays(self):
        self.herdr(*[(n, p) for n, _, p in LIVE], pane_close_fail=True)
        self.halt(code=1)
        self.env.sql("UPDATE agents SET stop_failed_kind='process-alive' WHERE name='zz-coder'")
        self.ok("start", "--no-up")
        r = self.env.sql("SELECT stop_requested_at, stop_failed_kind FROM agents WHERE name='zz-coder'")[0]
        self.assertIsNotNone(r["stop_requested_at"])
        self.assertEqual(r["stop_failed_kind"], "process-alive")


class StartBringsBackQueuedHq(HaltBase):
    def test_rows_the_halt_cancelled_come_back_and_those_the_owner_cancelled_do_not(self):
        self.herdr(("zz-coder", "p1"))
        self.env.sql("UPDATE agents SET status='queued' WHERE name IN ('zz-boss','zz-lead')")
        self.ok("dequeue", "zz-lead")
        self.halt()
        self.assertEqual(self.statuses()["zz-boss"], "cancelled")
        self.ok("start")
        st = self.statuses()
        self.assertIn(st["zz-boss"], ("queued", "starting", "live"))
        self.assertEqual(st["zz-lead"], "cancelled")
        self.assertEqual(st["zz-queued"], "cancelled")   # workers are the director's to start again


class WhileHalted(HaltBase):
    def setUp(self):
        super().setUp()
        self.halt()

    def test_spawn_is_refused_for_every_role(self):
        for role in ("coder", "lead", "director"):
            with self.subTest(role):
                p = self.env.run("spawn", role, "--goal", "G-001")
                self.assertEqual(p.returncode, 3, p.stderr)
                self.assertIn(HALT_MSG, p.stderr)

    def test_judge_is_refused(self):
        p = self.env.run("judge", "--merge", "T-0001", agent="zz-judge")
        self.assertEqual(p.returncode, 3, p.stderr)
        self.assertIn(HALT_MSG, p.stderr)

    def test_the_tick_starts_wakes_and_nudges_nobody(self):
        self.env.sql("INSERT INTO messages(sender,recipient,kind,subject,body,created) "
                     "VALUES('x','zz-boss','escalation','s','', '2026-01-01T00:00:00+00:00')")
        before = len(self.env.calls("herdr"))
        self.ok("tick", extra_env=FAST)
        verbs = {tuple(c["argv"][:2]) for c in self.env.calls("herdr")[before:]}
        for verb in (("agent", "prompt"), ("agent", "send-keys"), ("pane", "split"), ("tab", "new"), ("agent", "start")):
            self.assertNotIn(verb, verbs)
        self.assertEqual(self.env.sql("SELECT count(*) n FROM agents WHERE status IN ('live','starting','queued')")[0]["n"], 0)
        self.assertEqual(self.env.sql("SELECT count(*) n FROM events WHERE action IN ('spawn','boss-wake','workflow-tick')")[0]["n"], 0)

    def test_start_clears_the_halt_and_spawn_is_accepted_again(self):
        p = self.env.run("start", "--no-up", "--reason", "back")
        self.assertEqual(p.returncode, 0, p.stderr)
        self.assertEqual(self.halted(), "0")
        self.assertEqual([e["detail"] for e in self.events("start")], ["back"])
        p = self.env.run("spawn", "coder", "--goal", "G-001", "--name", "zz-new")
        self.assertNotIn(HALT_MSG, p.stderr)
        self.assertEqual(self.env.sql("SELECT goal_id FROM tasks WHERE id='T-0001'")[0]["goal_id"], "G-001")
        self.assertEqual(self.env.sql("SELECT status FROM goals WHERE id='G-001'")[0]["status"], "active")


class NotHalted(HaltBase):
    def test_spawn_is_accepted_when_not_halted(self):
        p = self.env.run("spawn", "coder", "--goal", "G-001", "--name", "zz-new")
        self.assertNotIn(HALT_MSG, p.stderr)
        self.assertTrue(self.env.sql("SELECT 1 FROM agents WHERE name='zz-new'"))


if __name__ == "__main__":
    unittest.main()
