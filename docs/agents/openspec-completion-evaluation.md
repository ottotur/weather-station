# OpenSpec apply completion evaluation

Use this evaluator for a recorded, task-tracked OpenSpec implementation run.
It is a retrospective check, not a live OpenCode stop hook.

1. Capture the final `openspec instructions apply --change <name> --json`
   output, including `state`, `taskTrackingConfigured` and `progress`.
2. Annotate the actual final outcome as `completed` or `paused`. For a pause,
   provide `stopReason.kind` (`blocker`, `clarification`, `error` or
   `user_interrupt`) and a specific `stopReason.detail` grounded in the
   transcript. Do not invent a reason to make the evaluation pass.
3. Wrap the captured output and annotation in JSON and run:

   ```sh
   python3 tools/evaluate_openspec_completion.py < evaluation.json
   ```

For example, an annotated completion can wrap the unmodified CLI output:

```json
{
  "apply": {
    "state": "all_done",
    "taskTrackingConfigured": true,
    "progress": {"total": 6, "complete": 6, "remaining": 0}
  },
  "outcome": "completed"
}
```

The evaluator exits nonzero for an incomplete completion, an unreasoned
pause, inconsistent progress or invalid input. A passing pause means only
that a reason was recorded: a reviewer must still check its truth and
whether it justified stopping. The evaluator does not read the transcript
or determine whether the user requested implementation.
An OpenSpec `blocked` response can have zero tasks when the task artifact is
missing; it still requires a stated reason and cannot be reported completed.

The anonymized `tests/agent_workflow/fixtures/premature-completion.json`
records the earlier 1/6 premature stop and must fail evaluation. Run the
evaluator's regression suite with:

```sh
python3 -B -m unittest discover -s tests/agent_workflow -v
```
