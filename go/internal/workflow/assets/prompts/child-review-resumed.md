Next review in this story run, in the same session: you keep what you learned from the earlier rounds.

Child: `{child}` (story `{story}`), review round {round} of {max_rounds}.
Commits to review, and only these (this child's own commits):

{commits}

The branch as it stands for your tests is at `{head_sha}`; this child's work started from `{base_sha}`.

{previous_findings}

Same rules as before: this is not a pull request review, no waiting for CI, change nothing. Follow the same steps as in your first review: read the child (`hivemill-workflow tsr show {child}`), read the builder's comment, read each listed commit with `git show <hash>`, check criteria, tests, correctness and rules in that order, run the tests, and end your last message with exactly one fenced JSON block, `{"verdict": "pass" or "changes", "notes": "..."}`, and nothing after it.
