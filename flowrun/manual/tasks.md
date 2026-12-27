# Tasks

## What it is for

Lists all tasks with goal, agent, pull request, cost and time. From here you open one. The page loads again every 60 seconds.

## Address

`/tasks`. The menu leads here.

## What you can use

| Name on the page | Id | Kind | What using it causes | Effect | How sure |
| --- | --- | --- | --- | --- | --- |
| ^{{status}} \[0-9\]+$ | `tasks.status-filter` | link | Changes nothing. | none | seen |
| Filters: only one goal | `tasks.filters` | button | Opens or closes a part of the page. This browser remembers it; nothing is sent. | change | seen |
| {{task}} | `tasks.open-task` | link | Changes nothing. Opens "Task". | none | seen |
| ^{{column}}( \[↑↓\])?$ | `tasks.sort` | link | Changes nothing. | none | seen |
| The finished tasks | `tasks.done` | button | Opens or closes a part of the page. This browser remembers it; nothing is sent. | change | seen |

## Take care

Nothing here costs something or cannot be taken back.

## Not reached

The rows of finished tasks, which are folded away, and the choice of one goal inside Filters.

## Notes
