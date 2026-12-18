package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

type VerificationResolution struct {
	Step    string
	Result  any
	Failure error
}

func (e *Engine) ReconcileInterrupted(ctx context.Context) error {
	tx, err := e.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	_, err = tx.ExecContext(ctx, "UPDATE jobs SET state='interrupted',step=?,error='',cancellable=0,finished_at=NULL WHERE state='running' AND kind='runtime' AND EXISTS(SELECT 1 FROM settings s WHERE s.key='runtime-pending:'||jobs.instance_id)", AwaitingVerificationStep)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE jobs SET state='interrupted',error='Panel stopped during execution. Inspect the retained staging data and recovery report before retrying.',finished_at=? WHERE state='running'", now)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (e *Engine) ResolveAwaitingVerification(ctx context.Context, id string, outcome VerificationResolution) error {
	if !model.ValidID(id) || outcome.Step == "" || len(outcome.Step) > 2048 {
		return errors.New("invalid runtime verification resolution")
	}
	data, err := json.Marshal(outcome.Result)
	if err != nil {
		return err
	}
	state, message := "succeeded", ""
	if outcome.Failure != nil {
		state, message = "failed", outcome.Failure.Error()
	}
	if len(message) > 4096 {
		message = message[:4096]
	}
	result, err := e.DB.ExecContext(ctx, "UPDATE jobs SET state=?,step=?,error=?,result=?,progress=CASE WHEN ?='succeeded' THEN 100 ELSE progress END,finished_at=? WHERE id=? AND state='interrupted' AND step=?", state, outcome.Step, message, string(data), state, time.Now().Unix(), id, AwaitingVerificationStep)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated == 1 {
		e.signal()
		return nil
	}
	job, err := e.Get(ctx, id)
	if err != nil {
		return err
	}
	if job.State == "running" || job.State == "succeeded" || job.State == "failed" || job.State == "cancelled" {
		return nil
	}
	return errors.New("job is not awaiting runtime startup verification")
}
