# The fork's systemd user units, read by install.sh (seam S97, docs/fork-seams.md): the story-run engine's timer
# (docs/workflow-engine.md). Its tick does nothing until the workflow_engine setting is on.
units+=(hivemill-workflow.service hivemill-workflow.timer)
enable+=(hivemill-workflow.timer)
