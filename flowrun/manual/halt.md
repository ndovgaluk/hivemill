# Urgent stop

## What it is for

Stops the whole factory at once, or starts it again after such a stop. The page says first what will happen.

## Address

`/halt`. The button Urgent stop at the top of every page leads here, at a local address.

## What you can use

| Name on the page | Id | Kind | What using it causes | Effect | How sure |
| --- | --- | --- | --- | --- | --- |
| Reason | `halt.reason` | field | Enter presses "Stop everything now". Stops every agent of the factory at once, in the middle of its work, and cancels those that wait. Nothing starts or merges any more. Start again brings back only the boss, the director and the leads. If that takes longer than 10 seconds, the page says that it could not run, although a part of it is done: look at agents.running. If the factory's tick is busy at that moment nothing is stopped, although no error is shown: halt.start-again is visible only when the factory is really halted. | none | seen |
| Stop everything now | `halt.stop-all` | button | Stops every agent of the factory at once, in the middle of its work, and cancels those that wait. Nothing starts or merges any more. Start again brings back only the boss, the director and the leads. If that takes longer than 10 seconds, the page says that it could not run, although a part of it is done: look at agents.running. If the factory's tick is busy at that moment nothing is stopped, although no error is shown: halt.start-again is visible only when the factory is really halted. Then "halt.start-again" is visible. | irreversible | seen |
| Start again | `halt.start-again` | button | Starts the boss, the director and the leads again. They are AI agents, which cost, and they start others for the open tasks. The factory also merges finished pull requests into the main branch again. It takes a while: agents.running shows them. | irreversible | from the code only |

## Take care

- **Stop everything now** (`halt.stop-all`, irreversible): Stops every agent of the factory at once, in the middle of its work, and cancels those that wait. Nothing starts or merges any more. Start again brings back only the boss, the director and the leads. If that takes longer than 10 seconds, the page says that it could not run, although a part of it is done: look at agents.running. If the factory's tick is busy at that moment nothing is stopped, although no error is shown: halt.start-again is visible only when the factory is really halted. Then "halt.start-again" is visible.
- **Start again** (`halt.start-again`, irreversible): Starts the boss, the director and the leads again. They are AI agents, which cost, and they start others for the open tasks. The factory also merges finished pull requests into the main branch again. It takes a while: agents.running shows them.

## Not reached

Start again: it shows only while the factory is halted, so it is written from the code.

## Notes
