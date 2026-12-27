# Goal

## What it is for

Shows one goal: what it is for, its tasks, its cost, and a flow debugger. The debugger draws the agents as boxes and their messages as arrows, with a timeline below, and shows where time and money went. Pause, Resume and Stop open a page that asks first.

## Address

`/goal/{goal}`. `{goal}` is the key of the goal, such as `G-002`. The page Goals lists them.

## What you can use

| Name on the page | Id | Kind | What using it causes | Effect | How sure |
| --- | --- | --- | --- | --- | --- |
| ^Pause goal | `goal.pause` | link | Changes nothing. Opens "Goal control". | none | seen |
| ^Resume goal | `goal.resume` | link | Changes nothing. Opens "Goal control". | none | from the code only |
| ^Stop goal | `goal.stop` | link | Changes nothing. Opens "Goal control". | none | seen |
| ^Intent | `goal.intent` | region |  | only to look at | seen |
| ^Teams | `goal.teams` | region |  | only to look at | seen |
| ^Cost and time | `goal.cost` | region |  | only to look at | seen |
| ^Success criteria | `goal.criteria` | region |  | only to look at | seen |
| ^Tasks | `goal.tasks` | region |  | only to look at | seen |
| {{task}} | `goal.open-task` | link | Changes nothing. Opens "Task". | none | seen |
| Summary | `goal.flow-summary` | region |  | only to look at | seen |
| Diagram | `goal.flow-diagram` | region |  | only to look at | seen |
| Timeline | `goal.flow-timeline` | region |  | only to look at | seen |
| Inspector | `goal.flow-inspector` | region |  | only to look at | seen |
| Longest wait | `goal.flow-longest-wait` | button | Changes nothing. | none | seen |
| ^Rejections \[0-9\]+: open the list$ | `goal.flow-rejections` | button | Changes nothing. Then "goal.flow-rejections-close" is visible. | none | seen |
| Close | `goal.flow-rejections-close` | button | Changes nothing. | none | from the code only |
| Time | `goal.flow-time` | button | Changes nothing. | none | seen |
| Cost | `goal.flow-cost` | button | Changes nothing. | none | seen |
| Zoom out | `goal.flow-zoom-out` | button | Changes nothing. | none | seen |
| Zoom in | `goal.flow-zoom-in` | button | Changes nothing. | none | seen |
| Fit | `goal.flow-fit` | button | Changes nothing. | none | seen |
| {{box}} | `goal.flow-box` | button | Changes nothing. | none | seen |
| ^\[0-9\]+ findings? on {{box}}$ | `goal.flow-findings` | button | Changes nothing. | none | seen |
| {{from}} to {{to}}: | `goal.flow-arrow` | button | Changes nothing. | none | seen |
| Lanes | `goal.flow-lanes` | button | Changes nothing. | none | seen |
| Sequence | `goal.flow-sequence` | button | Changes nothing. | none | seen |
| Prev event | `goal.flow-previous` | button | Changes nothing. | none | seen |
| Next event | `goal.flow-next` | button | Changes nothing. | none | seen |
| ^(Expand\|Collapse) all$ | `goal.flow-expand` | button | Changes nothing. | none | seen |
| {{box}} | `goal.flow-lane` | button | Changes nothing. | none | seen |
| Timeline zoom out | `goal.flow-timeline-zoom-out` | button | Changes nothing. | none | seen |
| Timeline zoom in | `goal.flow-timeline-zoom-in` | button | Changes nothing. | none | seen |
| Retry | `goal.flow-retry` | button | Changes nothing. | none | from the code only |
| Copy reference | `goal.flow-copy-key` | button | Replaces what is in the clipboard. Nothing is sent. | change | from the code only |
| Copy the selected part as a text for an agent | `goal.flow-copy` | button | Replaces what is in the clipboard. Nothing is sent. | change | from the code only |

## Take care

Nothing here costs something or cannot be taken back.

## Not reached

Resume, because no goal was held. The windows that open after a press in the debugger, their lists, and the lines and copy buttons of the Inspector: they show only after a press. In the diagram the key C copies what is selected. The marks of single events, because their names hold texts of the agents. The Taskosaur links and their copy buttons, which only story runs have.

## Notes
