Every child is built and reviewed. Open the one pull request for the whole branch now.

Title: `{title}`

Body, on standard input. It already follows the repository's pull request template and lists each story with its children; keep its headings and add nothing above them:

{body}

Steps, each command alone in its own call:

1. Bring the branch up to date with the base branch if it is behind: `git fetch origin`, then `git merge origin/{base}` as a separate call; run the affected tests again if the merge changed files, and push.
2. Write `.hivemill/findings.json` for your head and `.hivemill/evidence.json` as your role prompt describes (the findings of the child reviews are already resolved; list none that are open).
3. `hivemill pr create --title '{title}' --body -` with the body above as a quoted heredoc.
4. Push and stop; the runner watches CI. A check runs when you stop. If it lists problems, fix them and stop again. After you stop with the check passed, the factory takes over: the runner reads the PR checks, a separate judge reads the PR, and the factory merges it. If CI is red or the judge rejects, you get a message: fix what it names in this same session, push, and stop again. To fix the body of your open PR, run `hivemill pr body --body -` with the whole new body.

Story task `{task}`: {child_count} children of {story_count} stories built and reviewed.{review_note}
