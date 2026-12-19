# Add a durable workflow or approval

Use a workflow, not a job, when work spans several effects or waits: wait for a human approval, sleep until a deadline, or call two providers in order. DBOS checkpoints each step in Postgres; after a crash the workflow resumes at the first unfinished step.

```go
func refund(ctx dbos.Context, r Refund) (string, error) {
	if _, err := dbos.RunAsStep(ctx, func(c context.Context) (struct{}, error) {
		return struct{}{}, recordPending(c, r) // idempotent write
	}, dbos.WithStepName("record pending")); err != nil {
		return "", err
	}
	decision, err := dbos.Recv[string](ctx, "decision", 24*time.Hour)
	if err != nil {
		return "", err
	}
	return dbos.RunAsStep(ctx, func(c context.Context) (string, error) {
		return applyDecision(c, r, decision) // provider call with an idempotency key
	}, dbos.WithStepName("apply decision"), dbos.WithStepMaxRetries(5))
}
```

- Register in `registerApp`: `dbos.RegisterWorkflow(r.Jobs.DBOS, refund, dbos.WithWorkflowName("refund"))`, before the workers start.
- Start it in the request's transaction, keyed by the business operation: `dbos.Enqueue[string](r.Jobs.DBOS, "jobs", "refund", r, dbos.WithEnqueueWorkflowID("refund-"+r.OrderID), dbos.WithEnqueueTransaction(tx))`. A repeated request finds the same workflow.
- Deliver the approval from an authorized route: `dbos.Send(r.Jobs.DBOS, "refund-"+orderID, "approve", "decision", dbos.WithIdempotencyKey(...))`. Check the caller may approve that workspace's refund before sending.
- After a crash, finished steps do not run again; the interrupted one runs again from its start, when a process starts with the same `DBOS__VMID` (`TestWorkflowResumesAfterTheProcessDies`). A step that pays or sends must carry an idempotency key built from the workflow's ID and the step, and the provider must honour it: otherwise a crash there charges twice. Put one effect in each step, so that a crash repeats only that one. A step that writes a file writes a temporary name and renames it.
- A program a step runs (`exec.CommandContext(c, "ffmpeg", ...)`) can outlive a killed server and still be writing when the step starts again: give each attempt its own temporary name.
- Code between steps must be deterministic: no clock, randomness, I/O or map iteration outside `RunAsStep`.
- Changing the steps of a workflow already in flight breaks its replay. Drain or finish old ones first, then bump `jobs.Version`.
- Schedules: `jobs.Schedule`, whose run may enqueue the workflow; global limits: `dbos.RegisterQueue` with `dbos.WithGlobalConcurrency` or `dbos.WithRateLimiter`.
- Inspect and repair with `dbos.ListWorkflows`, `dbos.GetWorkflowSteps`, `dbos.CancelWorkflow`, `dbos.ResumeWorkflow`.

## Verification

Test the approval path end to end. The battery's test already kills a process inside a step and resumes it; test your own steps for what it cannot know: call each one twice and assert exactly one external effect. Run `gobatt check`.
