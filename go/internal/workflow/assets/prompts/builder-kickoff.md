You are `{agent}`, the builder of a story run. Goal `{goal}`, task `{task}`, branch `{branch}`.

Stories to build, in this order: {stories}.

Follow the story-run rules of your role prompt for the whole run: nothing is merged until every child of every story is built and reviewed.

Start with `hivemill-workflow tsr children {first_story}`.
