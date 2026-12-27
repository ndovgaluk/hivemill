# Task

## What it is for

Shows one task: its flow through coder, reviewer, QA and judge, what each of them said, what it cost, and each attempt. The flow debugger works as on the page Goal.

## Address

`/task/{task}`. `{task}` is the key of the task, such as `T-0010`. The page Tasks lists them.

## What you can use

| Name on the page | Id | Kind | What using it causes | Effect | How sure |
| --- | --- | --- | --- | --- | --- |
| ^Verdicts | `task.verdicts` | region |  | only to look at | seen |
| ^Lifecycle | `task.lifecycle` | region |  | only to look at | seen |
| ^Cost and tokens | `task.cost` | region |  | only to look at | seen |
| ^PR cycle | `task.pr-cycle` | region |  | only to look at | seen |
| Summary | `task.flow-summary` | region |  | only to look at | seen |
| Diagram | `task.flow-diagram` | region |  | only to look at | seen |
| Timeline | `task.flow-timeline` | region |  | only to look at | seen |
| Inspector | `task.flow-inspector` | region |  | only to look at | seen |
| Longest wait | `task.flow-longest-wait` | button | Changes nothing. | none | seen |
| ^Rejections \[0-9\]+: open the list$ | `task.flow-rejections` | button | Changes nothing. Then "task.flow-rejections-close" is visible. | none | seen |
| Close | `task.flow-rejections-close` | button | Changes nothing. | none | from the code only |
| Time | `task.flow-time` | button | Changes nothing. | none | seen |
| Cost | `task.flow-cost` | button | Changes nothing. | none | seen |
| Zoom out | `task.flow-zoom-out` | button | Changes nothing. | none | seen |
| Zoom in | `task.flow-zoom-in` | button | Changes nothing. | none | seen |
| Fit | `task.flow-fit` | button | Changes nothing. | none | seen |
| {{box}} | `task.flow-box` | button | Changes nothing. | none | seen |
| ^\[0-9\]+ findings? on {{box}}$ | `task.flow-findings` | button | Changes nothing. | none | seen |
| {{from}} to {{to}}: | `task.flow-arrow` | button | Changes nothing. | none | seen |
| Lanes | `task.flow-lanes` | button | Changes nothing. | none | seen |
| Sequence | `task.flow-sequence` | button | Changes nothing. | none | seen |
| Prev event | `task.flow-previous` | button | Changes nothing. | none | seen |
| Next event | `task.flow-next` | button | Changes nothing. | none | seen |
| ^(Expand\|Collapse) all$ | `task.flow-expand` | button | Changes nothing. | none | seen |
| {{box}} | `task.flow-lane` | button | Changes nothing. | none | seen |
| Timeline zoom out | `task.flow-timeline-zoom-out` | button | Changes nothing. | none | seen |
| Timeline zoom in | `task.flow-timeline-zoom-in` | button | Changes nothing. | none | seen |
| Retry | `task.flow-retry` | button | Changes nothing. | none | from the code only |
| Copy reference | `task.flow-copy-key` | button | Replaces what is in the clipboard. Nothing is sent. | change | from the code only |
| Copy the selected part as a text for an agent | `task.flow-copy` | button | Replaces what is in the clipboard. Nothing is sent. | change | from the code only |

## Take care

Nothing here costs something or cannot be taken back.

## Not reached

The windows that open after a press in the debugger, their lists, and the lines and copy buttons of the Inspector. In the diagram the key C copies what is selected. The marks of single events, because their names hold texts of the agents. The folded attempts under Lifecycle.

## Notes
