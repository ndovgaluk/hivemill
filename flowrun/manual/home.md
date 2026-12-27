# Overview

## What it is for

Shows the whole factory at a glance: what waits for the owner, the open goals, the machine, the agents at work, and what was merged last. The menu leads to all other pages. The page loads again every 60 seconds.

## Address

`/`. The menu is on every page and is described only here.

## What you can use

| Name on the page | Id | Kind | What using it causes | Effect | How sure |
| --- | --- | --- | --- | --- | --- |
| Main | `home.menu` | region |  | only to look at | seen |
| ^Overview( \|$) | `home.menu-overview` | link | Changes nothing. Opens "Overview". | none | seen |
| Goals | `home.menu-goals` | link | Changes nothing. Opens "Goals". | none | seen |
| Tasks | `home.menu-tasks` | link | Changes nothing. Opens "Tasks". | none | seen |
| ^Agents( \|$) | `home.menu-agents` | link | Changes nothing. Opens "Agents". | none | seen |
| Throughput | `home.menu-throughput` | link | Changes nothing. Opens "Throughput". | none | seen |
| Quality | `home.menu-quality` | link | Changes nothing. Opens "Quality". | none | seen |
| Tokens | `home.menu-tokens` | link | Changes nothing. Opens "Tokens". | none | seen |
| Changelog | `home.menu-changelog` | link | Changes nothing. Opens "Changelog". | none | seen |
| Resources | `home.menu-resources` | link | Changes nothing. Opens "Resources". | none | seen |
| Settings | `home.menu-settings` | link | Changes nothing. Opens "Settings". | none | seen |
| , {{goal}}, | `home.menu-goal` | link | Changes nothing. Opens "Goal". | none | seen |
| The last finished goals, in the menu | `home.menu-finished-goals` | button | Opens or closes a part of the page. This browser remembers it; nothing is sent. | change | seen |
| The tasks in work, in the menu | `home.menu-tasks-in-work` | button | Opens or closes a part of the page. This browser remembers it; nothing is sent. | change | seen |
| The last finished tasks, in the menu | `home.menu-finished-tasks` | button | Opens or closes a part of the page. This browser remembers it; nothing is sent. | change | seen |
| ^\[0-9\]+ items? needs? you$ | `home.needs-you-count` | link | Changes nothing. Opens "Overview". | none | seen |
| Urgent stop | `home.urgent-stop` | link | Changes nothing. Opens "Urgent stop". | none | seen |
| {{org}} | `home.org-filter` | link | Changes nothing. | none | seen |
| {{theme}} | `home.theme` | button | This browser remembers the colours. Nothing is sent. | change | seen |
| ^Needs you | `home.needs-you` | region |  | only to look at | seen |
| ^Goals | `home.goals` | region |  | only to look at | seen |
| ^System | `home.system` | region |  | only to look at | seen |
| ^Agents running | `home.agents` | region |  | only to look at | seen |
| ^Shipped | `home.shipped` | region |  | only to look at | seen |
| ^Quality | `home.quality` | region |  | only to look at | seen |
| All goals | `home.all-goals` | link | Changes nothing. Opens "Goals". | none | seen |
| All agents | `home.all-agents` | link | Changes nothing. Opens "Agents". | none | seen |
| Details | `home.quality-details` | link | Changes nothing. Opens "Quality". | none | seen |

## Take care

Nothing here costs something or cannot be taken back.

## Not reached

The menu of a phone, at the bottom of a narrow window. The folded goals and teams in the list of goals. The links to single goals, tasks, pull requests and Taskosaur in the lists: use the pages Goals and Tasks for them. While the factory is halted, a line at the top of every page leads to Urgent stop.

## Notes
