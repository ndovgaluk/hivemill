# Taskosaur on the Go runner

The fork can connect the factory to Taskosaur, a task manager: a goal or task can point at Taskosaur tasks, and the factory can read and update them. The connection is optional: a factory without the two config files below runs as upstream's does, and nothing on its pages changes.

## Config files

Two files in the owner's `~/.config/factory` folder:

| File | Holds |
|---|---|
| `tsr-url` | the Taskosaur API base address, one line, for example `https://tsr.example.com/api` |
| `tsr-token` | the API token, one line |

Each must be a regular file (not a symlink), mode `0600`, owned by the user who runs the factory, and not empty. A file that breaks a rule is refused with its path and the rule, never its content. The token never appears in messages, logs or events, and an error message has the address removed.

## Client

`go/internal/tsr` (standard library only), the same package as on the fork's `main` line. `tsr.Load(dir)` reads the two files; `tsr.New(url, token)` builds a client directly. Its methods:

- `TaskByKey(key)`: one task by its key.
- `Children(task)`: the task's child tasks.
- `Statuses(projectID)`, `SetStatus(taskID, statusID)`: the project's statuses, and moving a task.
- `Comment(taskID, markdown)`: add a comment.
- `AgentCheck(taskID, kind, result, agentName, ref)`: record a review or QA mark.
- `LinkCommit(taskIDs, sha, message)`: link a commit to tasks.
- `Attachments(taskID)`, `AttachmentByID(id)`, `Download(attachmentID, w)`: a task's files.

Requests time out after 15 s and are tried up to 3 times, 2 s apart.

## Links

A goal or a task can carry Taskosaur keys, stored in the factory database's table `fork_tsr_links` (key, goal or task, kind, created). Each link names exactly one goal or one task. Its kind is `story` (the Taskosaur story the goal or task implements) or `child` (one of the story's tasks). A key is letters or digits, a dash, then digits, for example `DEV-12`; anything else is refused. Linking the same key again keeps one row.

A key's page is the setting `tsr_web_url` followed by `/tasks/` and the key. Set it with `hivemill config tsr_web_url https://tsr.example.com`. The value must be an `http` or `https` address with no spaces, quotes or query, and a trailing `/` is removed. It is empty by default; empty means no links are drawn on the pages.

## Commands

For the owner only: a session's call is refused with exit 3.

| Command | Does |
|---|---|
| `hivemill tsr link KEY --goal G` or `--task T` `[--kind story\|child]` | links the key; the kind defaults to `story` for a goal and `child` for a task |
| `hivemill tsr unlink KEY --goal G` or `--task T` | removes the link |
| `hivemill tsr links [--goal G]` | one line per link: key, goal or task, kind, created |
| `hivemill tsr show KEY` | the task: title, type, status, size, complexity, description, e2e tests, attachments |
| `hivemill tsr children KEY` | the task's children: key, status, title |
| `hivemill tsr attachments KEY` | the task's files: id, size, type, name |

`link`, `unlink` and `links` work without the config files. `show`, `children` and `attachments` need both files and name the missing or wrong one.

## In the console

Every page answer carries `derived.tsr`: the web address (only when it starts with `http://` or `https://`) and the links by goal and by task, read once per request; an empty object when there are no links. The React console draws a key chip (`web/app/src/components/TsrChip.tsx`) next to linked goals and tasks and a Taskosaur card on the goal screen; `docs/fork-features-on-go-runner.md` "Taskosaur" says where.

## Not yet on the Go runner

These need the fork's story-run engine and come with it:

- the engine as the only source of a story's tasks;
- agent commands for sessions with the "own run" limit, and the `comment` and `status` commands;
- review marks, commit links and the closing comment;
- moving the children and the story to Done, and the `taskosaur-error` retry.

The Settings row for `tsr_web_url` is a separate part of the port.

## How the boss plans

When the owner gives a wish, not task keys, the boss plans before it builds (HM-151): analysis, design, then a
decomposition into self-contained Taskosaur stories and tasks, each with a size and a complexity (larger than M becomes
a story with children of M or smaller), and a self-grilling that leaves no question open. Only questions that change
what the owner gets go to the owner. Work then starts only from those tasks. The steps are in the boss's fork addendum
(`go/internal/hm/assets/fork/boss-story-runs.md`, added at boss start through seam S98; upstream's `boss.md` is not
changed).

- `hivemill tsr create --type STORY|TASK --parent KEY --title TEXT --size S --complexity N --agent-minutes M --human-minutes M --labels L --file F --goal G` creates
  the task in Taskosaur (in the To Do status of the epic's project) and links it to the goal with its estimate, so the
  start rule of [fork-price-limits.md](fork-price-limits.md) accepts the goal.
- `hivemill tsr set KEY --size S --complexity N` changes the rating in Taskosaur and refreshes its links.
- **Scope:** settings `fork_tsr_epic` (the epic key) and `fork_tsr_project` (its project slug, optional), group
  "Taskosaur". The parent must be the epic or a story directly under it; with no epic set, nothing is created.
- **Who:** the owner, and the boss for goals the boss or the planner made. Every other session is refused (exit 3).
  The Taskosaur token stays with the factory process.
- **Born startable:** `create` needs `--agent-minutes` and `--human-minutes` (Taskosaur's `originalEstimate` and
  `humanEstimate`) and `--labels` (names of the project's labels; an unknown name creates nothing). `set` takes the
  same three as optional.
