# Goal control

## What it is for

Asks before a goal is paused, resumed or stopped, and says what will happen. Opening it changes nothing.

## Address

`/goal-control?goal={goal}&action={action}`. `{goal}` is the key of the goal, `{action}` is `pause`, `resume` or `stop`. The page Goal leads here.

## What you can use

| Name on the page | Id | Kind | What using it causes | Effect | How sure |
| --- | --- | --- | --- | --- | --- |
| Reason | `goal-control.reason` | field | Enter presses the button beside it. With stop: Stops all agents of the goal and cancels it for good. A stopped goal cannot be resumed. Its pull requests are not closed, and one that is already reviewed can still be merged. If that takes longer than 10 seconds, the page says that it could not run, although a part of it is done: look at agents.running. | none | seen |
| Pause the goal | `goal-control.pause` | button | Stops every agent of the goal at once, in the middle of its work, and none starts until Resume, which starts new ones. A pull request that is already reviewed can still be merged. If that takes longer than 10 seconds, the page says that it could not run, although a part of it is done: look at agents.running. Opens "Goal". | irreversible | seen |
| Resume the goal | `goal-control.resume` | button | Lets the goal go on: the factory starts new AI agents for its open tasks, which cost. Their work goes to GitHub as pull requests and comments, and in the end it is merged into the main branch. It takes a while: agents.running shows them. Opens "Goal". | irreversible | seen |
| Stop the goal | `goal-control.stop` | button | Stops all agents of the goal and cancels it for good. A stopped goal cannot be resumed. Its pull requests are not closed, and one that is already reviewed can still be merged. If that takes longer than 10 seconds, the page says that it could not run, although a part of it is done: look at agents.running. Opens "Goal". | irreversible | seen |

## Take care

- **Pause the goal** (`goal-control.pause`, irreversible): Stops every agent of the goal at once, in the middle of its work, and none starts until Resume, which starts new ones. A pull request that is already reviewed can still be merged. If that takes longer than 10 seconds, the page says that it could not run, although a part of it is done: look at agents.running. Opens "Goal".
- **Resume the goal** (`goal-control.resume`, irreversible): Lets the goal go on: the factory starts new AI agents for its open tasks, which cost. Their work goes to GitHub as pull requests and comments, and in the end it is merged into the main branch. It takes a while: agents.running shows them. Opens "Goal".
- **Stop the goal** (`goal-control.stop`, irreversible): Stops all agents of the goal and cancels it for good. A stopped goal cannot be resumed. Its pull requests are not closed, and one that is already reviewed can still be merged. If that takes longer than 10 seconds, the page says that it could not run, although a part of it is done: look at agents.running. Opens "Goal".

## Not reached

The page of a goal that is held already.

## Notes
