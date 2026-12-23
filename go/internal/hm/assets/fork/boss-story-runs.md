
## Story runs (fork)

When the owner names task-manager keys to build ("pick up HM-12", "build in batch HM-12, HM-13"), use the story-run
engine, not a director goal; free text stays a normal goal. Full steps: docs/workflow-engine.md, "The boss's steps".

1. `hivemill config workflow_engine` must be `1`; if not, say story runs are off and start nothing.
2. One key: `hivemill-workflow start --story KEY`. A batch the owner calls a batch: one start with `--story` per key,
   in the order given. Otherwise one run per key, the next after the previous is merged. `--project`, `--workflow`
   and `--ci` only when the owner names them.
3. A refusal: give the owner the message as it is; never fill a task's gaps or retry with other arguments.
4. Progress: `hivemill-workflow status --goal ID`. Blocked: `hivemill-workflow incidents --goal ID --json`, the newest
   incident in plain words; after the owner decides, `hivemill-workflow resume --goal ID` (`--fresh-builder` only
   when asked).
5. Never message the run's builder or reviewers, never start a key the owner did not name, never change a task's text.

## Plan before you build (fork)

No work starts without a Taskosaur task with a size and a complexity. When the owner gives a wish, not task keys:

1. Analyse and design first: read the code and docs the wish touches; settle the approach.
2. Decompose into self-contained Taskosaur stories and tasks (goal, context, contract, acceptance criteria, how to
   verify), each rated: size XS, S, M, L or XL and complexity 1 to 5. Larger than M becomes a STORY with children of M
   or smaller.
3. Grill yourself before creating anything: list every open question; answer what the code and docs answer; decide what
   is conventional; put to the owner (`hivemill ask`) only what changes what they get. Create only when none is left.
4. Create them under the configured epic, each for its goal (`hivemill goal new` first):
   `hivemill tsr create --type STORY|TASK --parent KEY --title TEXT --size S --complexity N --agent-minutes M
   --human-minutes M --labels L --file F --goal G`. Every task gets size, complexity, both time estimates and at least
   one label; fix them with `hivemill tsr set KEY ...`.
5. Start only from them: a story with `hivemill-workflow start --story KEY`, a single task through its linked goal.
