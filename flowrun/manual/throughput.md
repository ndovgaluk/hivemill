# Throughput

## What it is for

Shows how much was merged, how long it took, and what one merged pull request costs. The page loads again every 60 seconds.

## Address

`/throughput`. The menu leads here.

## What you can use

| Name on the page | Id | Kind | What using it causes | Effect | How sure |
| --- | --- | --- | --- | --- | --- |
| {{days}} days | `throughput.range` | link | Changes nothing. | none | seen |
| ^Cost and tokens per merged PR | `throughput.cost` | region |  | only to look at | seen |
| ^Merges per day | `throughput.merges` | region |  | only to look at | seen |
| ^Where the time goes | `throughput.stages` | region |  | only to look at | seen |
| ^Per goal | `throughput.goals` | region |  | only to look at | seen |
| ^Slowest \[0-9\]+ tasks | `throughput.slowest` | region |  | only to look at | seen |

## Take care

Nothing here costs something or cannot be taken back.

## Not reached

The small i beside each number, which explains it. The headings that sort the slowest tasks: they show only when there are such tasks.

## Notes
