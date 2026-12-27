# Agents

## What it is for

Lists the agents at work, those that wait, and the teams. The page loads again every 60 seconds.

## Address

`/agents`. The menu leads here.

## What you can use

| Name on the page | Id | Kind | What using it causes | Effect | How sure |
| --- | --- | --- | --- | --- | --- |
| ^{{status}} \[0-9\]+$ | `agents.status-filter` | link | Changes nothing. | none | seen |
| Filters: organisation, role, runtime or goal | `agents.filters` | button | Opens or closes a part of the page. This browser remembers it; nothing is sent. | change | seen |
| About these states | `agents.states` | button | Opens or closes a part of the page. This browser remembers it; nothing is sent. | change | seen |
| ^Running | `agents.running` | region |  | only to look at | seen |
| ^Queued | `agents.queued` | region |  | only to look at | seen |
| ^Teams | `agents.teams` | region |  | only to look at | seen |

## Take care

Nothing here costs something or cannot be taken back.

## Not reached

The choices inside Filters, and the folded list of agents that have ended.

## Notes
