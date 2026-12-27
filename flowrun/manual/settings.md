# Settings

## What it is for

Changes how the factory works. Each row is one setting with a Save of its own. Nothing is saved before Save is pressed, or Enter in the two rows with a text field. Many settings make the factory start AI agents or merge by itself from then on: read "Take care" first.

## Address

`/settings`. The menu leads here. Settings can be changed only at a local address such as `127.0.0.1`. Elsewhere the page shows a command instead.

## What you can use

| Name on the page | Id | Kind | What using it causes | Effect | How sure |
| --- | --- | --- | --- | --- | --- |
| Reuse coder worktrees | `settings.worktree-reuse` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.worktree-reuse-save` | button | Saves the setting. Off: factory clean then deletes every free worktree that is kept for reuse, with the installed packages in it. On: it cleans finished worktrees for the next task, deletes files in them that git does not know, and the task's branch. | irreversible | seen |
| Free worktrees kept per project | `settings.worktree-pool-max` | field | Enter saves it, as the button does. With a smaller number factory clean deletes the free worktrees above it, with the installed packages in them. | none | seen |
| Save | `settings.worktree-pool-max-save` | button | Saves the setting. With a smaller number factory clean deletes the free worktrees above it, with the installed packages in them. | irreversible | seen |
| Coder self-review | `settings.coder-self-review` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.coder-self-review-save` | button | Saves the setting. On: each coder started from now on lets one more AI agent read its change, three for a risky one. Off: that reading is left out. | cost | seen |
| Lead parking | `settings.lead-parking` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.lead-parking-save` | button | Saves the setting. On: a parked lead's window is closed, and each message starts a fresh lead, an AI agent. Off: the factory wakes every parked team, one at each tick. AI agents cost, and a lead starts others. Their work goes to GitHub as pull requests and comments, and in the end it is merged into the main branch. | irreversible | seen |
| Start workers without the lead | `settings.lead-less-dispatch` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.lead-less-dispatch-save` | button | Saves the setting. On: from the next tick the factory writes missing task descriptions and builds ready tasks by itself, with AI agents, which cost. Their work goes to GitHub as pull requests and comments, and in the end it is merged into the main branch. | irreversible | seen |
| Start review when a PR opens | `settings.review-autospawn` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.review-autospawn-save` | button | Saves the setting. On: from the next tick the factory starts a reviewer and a QA agent for each pull request in review. They are AI agents, which cost, and they write comments on GitHub. When both agree, the pull request is judged and merged. | irreversible | seen |
| Coder hands off at PR open | `settings.coder-ci-handoff` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.coder-ci-handoff-save` | button | Saves the setting. Resume or Fresh: when the checks of a pull request fail, the factory starts its coder again, an AI agent, which costs. It does so once for each commit and only a few times for each task. The coder pushes to the pull request on GitHub. | irreversible | seen |
| PR check required before done | `settings.prcheck-required` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.prcheck-required-save` | button | Saves the setting. On: a coder cannot finish a task with a pull request before the check of its last commit has passed. | change | seen |
| Risk tiers | `settings.risk-tiers` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.risk-tiers-save` | button | Saves the setting. On: pull requests get a risk tier. If merging without a judge agent is on too, the factory then merges those of a low tier by itself. For the lowest tiers one agent does the work of reviewer and QA. | irreversible | seen |
| Merge without a judge agent | `settings.mech-merge` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.mech-merge-save` | button | Saves the setting. On: from the next tick the factory merges pull requests of a low risk tier into the main branch by itself. | irreversible | seen |
| Accept pull requests merged by hand on GitHub | `settings.hand-merge-accept` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.hand-merge-accept-save` | button | Saves the setting. On: the factory closes tasks whose pull request a person merged on GitHub, without its own checks. A closed task is recorded as merged. | irreversible | seen |
| Workflow engine | `settings.workflow-engine` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.workflow-engine-save` | button | Saves the setting. On: the factory builds its workflow engine and runs it. For stories that were started it starts AI agents, which cost, and can merge their work into the main branch. | irreversible | seen |
| Reviewer session in story runs | `settings.workflow-reviewer-session` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.workflow-reviewer-session-save` | button | Saves the setting. Fresh: each part of a story and each round of repairs gets a new reviewer, an AI agent, which costs more. Keep: one reviewer goes on. It counts from the next review. | cost | seen |
| TSR base URL | `settings.tsr-web-url` | field | Enter saves it, as the button does. Changes where the links to Taskosaur lead. This page cannot empty it again. | none | seen |
| Save | `settings.tsr-web-url-save` | button | Saves the setting. Changes where the links to Taskosaur lead. This page cannot empty it again. | change | seen |
| CI for new story runs | `settings.workflow-ci` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.workflow-ci-save` | button | Saves the setting. Local or None: story runs started from now on merge into the main branch by themselves, with None also without any test. | irreversible | seen |
| Nothing waits for GitHub in local mode | `settings.gate-ignore-pending-ci` | choice | Nothing is saved before Save is pressed. | none | seen |
| Save | `settings.gate-ignore-pending-ci-save` | button | Saves the setting. On: projects with the local test run merge without waiting for GitHub's checks. | irreversible | seen |
| What clears a change in {{project}} | `settings.gate-mode` | choice | Nothing is saved before Save in its row is pressed. | none | seen |
| Whether it was saved | `settings.result` | text |  | only to look at | from the code only |

## Take care

- **Save** (`settings.worktree-reuse-save`, irreversible): Saves the setting. Off: factory clean then deletes every free worktree that is kept for reuse, with the installed packages in it. On: it cleans finished worktrees for the next task, deletes files in them that git does not know, and the task's branch.
- **Save** (`settings.worktree-pool-max-save`, irreversible): Saves the setting. With a smaller number factory clean deletes the free worktrees above it, with the installed packages in them.
- **Save** (`settings.coder-self-review-save`, cost): Saves the setting. On: each coder started from now on lets one more AI agent read its change, three for a risky one. Off: that reading is left out.
- **Save** (`settings.lead-parking-save`, irreversible): Saves the setting. On: a parked lead's window is closed, and each message starts a fresh lead, an AI agent. Off: the factory wakes every parked team, one at each tick. AI agents cost, and a lead starts others. Their work goes to GitHub as pull requests and comments, and in the end it is merged into the main branch.
- **Save** (`settings.lead-less-dispatch-save`, irreversible): Saves the setting. On: from the next tick the factory writes missing task descriptions and builds ready tasks by itself, with AI agents, which cost. Their work goes to GitHub as pull requests and comments, and in the end it is merged into the main branch.
- **Save** (`settings.review-autospawn-save`, irreversible): Saves the setting. On: from the next tick the factory starts a reviewer and a QA agent for each pull request in review. They are AI agents, which cost, and they write comments on GitHub. When both agree, the pull request is judged and merged.
- **Save** (`settings.coder-ci-handoff-save`, irreversible): Saves the setting. Resume or Fresh: when the checks of a pull request fail, the factory starts its coder again, an AI agent, which costs. It does so once for each commit and only a few times for each task. The coder pushes to the pull request on GitHub.
- **Save** (`settings.risk-tiers-save`, irreversible): Saves the setting. On: pull requests get a risk tier. If merging without a judge agent is on too, the factory then merges those of a low tier by itself. For the lowest tiers one agent does the work of reviewer and QA.
- **Save** (`settings.mech-merge-save`, irreversible): Saves the setting. On: from the next tick the factory merges pull requests of a low risk tier into the main branch by itself.
- **Save** (`settings.hand-merge-accept-save`, irreversible): Saves the setting. On: the factory closes tasks whose pull request a person merged on GitHub, without its own checks. A closed task is recorded as merged.
- **Save** (`settings.workflow-engine-save`, irreversible): Saves the setting. On: the factory builds its workflow engine and runs it. For stories that were started it starts AI agents, which cost, and can merge their work into the main branch.
- **Save** (`settings.workflow-reviewer-session-save`, cost): Saves the setting. Fresh: each part of a story and each round of repairs gets a new reviewer, an AI agent, which costs more. Keep: one reviewer goes on. It counts from the next review.
- **Save** (`settings.workflow-ci-save`, irreversible): Saves the setting. Local or None: story runs started from now on merge into the main branch by themselves, with None also without any test.
- **Save** (`settings.gate-ignore-pending-ci-save`, irreversible): Saves the setting. On: projects with the local test run merge without waiting for GitHub's checks.

## Not reached

Save in the rows "What clears a change in …": all Save buttons have the same name, and these rows hold the name of a project, so a flowrun cannot tell them apart. Let the person press it, with a `do` step. It decides whether GitHub's checks or a local test run clear a merge.

## Notes
