# Tokens

## What it is for

Shows how many tokens the agents used and what that would cost, by day and by goal, task, agent, model or organisation. The page loads again every 60 seconds.

## Address

`/tokens`. The menu leads here.

## What you can use

| Name on the page | Id | Kind | What using it causes | Effect | How sure |
| --- | --- | --- | --- | --- | --- |
| {{period}} | `tokens.range` | link | Changes nothing. | none | seen |
| ^Claude usage | `tokens.usage` | region |  | only to look at | seen |
| ^By day | `tokens.days` | region |  | only to look at | seen |
| ^Breakdown | `tokens.breakdown` | region |  | only to look at | seen |
| By {{group}} | `tokens.group` | link | Changes nothing. | none | seen |
| How sure the split is | `tokens.attribution` | button | Opens or closes a part of the page. This browser remembers it; nothing is sent. | change | seen |

## Take care

Nothing here costs something or cannot be taken back.

## Not reached

The small i beside each number, which explains it. The rows of the breakdown.

## Notes
