# Flowruns for Hivemill

A flowrun shows a feature of Hivemill live, in the real dashboard. It is a scenario: a JSON file in `scenarios/`.

## Write one

1. Find what the person wants to see in `workflows/`, and read the pages of its screens in `manual/`.
2. Write the steps, with the ids from those pages only. If something is not there, say what is missing. Never guess an id.
3. Run `flowrun validate {this folder} --scenario {file}`, and repair what it names.

## The steps

| Step | Example |
|---|---|
| Open a screen | `{ "open": "goals", "say": "All goals, with their progress." }` |
| Open a screen that needs a value | `{ "open": "task", "with": { "task": "{{task}}" }, "say": "One task." }` |
| Show something | `{ "point": "task.verdicts", "say": "What the reviewers said." }` |
| Press, here the key of one goal | `{ "click": "goals.open-goal", "with": { "goal": "{{goal}}" }, "say": "One goal." }` |
| Type | `{ "type": "goal-control.reason", "text": "Waits for the design", "expect": { "element": "goal-control.reason", "is": "filled" }, "say": "Why the goal is paused." }` |
| Make sure of something | `{ "check": "task.verdicts", "is": "visible" }` |
| Let the person do it | `{ "do": "Press Save in the row of your project.", "done": "I pressed it" }` |
| End | `{ "end": "completed" }` |

`say` tells the person why, not only what. `expect` names what shows that a press or a text did what it should. Before an element with the effect `cost` or `irreversible` the person is asked: "Take care" on its page says what is spent or gone.

In Hivemill almost everything only shows something. What acts is on three pages: Settings, Urgent stop and Goal control. There it acts on real agents, so show those pages and let the person decide.

Most pages load again every 60 seconds. Keep the steps on such a page few; Goal, Task and Settings stay as they are.

`scenarios/look-around.json` is a whole example.

## Pages

- [Overview](manual/home.md): the whole factory at a glance
- [Goals](manual/goals.md): all goals and how far they are
- [Tasks](manual/tasks.md): all tasks
- [Goal](manual/goal.md): one goal: its tasks, its cost and its flow
- [Task](manual/task.md): one task: its flow, its verdicts and its cost
- [Agents](manual/agents.md): the agents at work and those that wait
- [Resources](manual/resources.md): whether the machine has room for another agent
- [Throughput](manual/throughput.md): how much was merged, and how fast
- [Quality](manual/quality.md): how often work was sent back
- [Tokens](manual/tokens.md): what the agents used
- [Changelog](manual/changelog.md): what was merged
- [Settings](manual/settings.md): how the factory works
- [Urgent stop](manual/halt.md): stops the whole factory, or starts it again
- [Goal control](manual/goal-control.md): asks before a goal is paused, resumed or stopped
