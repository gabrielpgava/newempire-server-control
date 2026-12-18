package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func (e *Engine) Start(ctx context.Context, workers int) error {
	if err := e.ReconcileInterrupted(ctx); err != nil {
		return err
	}
	return e.StartWorkers(ctx, workers)
}

func (e *Engine) StartWorkers(ctx context.Context, workers int) error {
	for range workers {
		e.wg.Add(1)
		go func() { defer e.wg.Done(); e.worker(ctx) }()
	}
	return nil
}

func (e *Engine) Wait() { e.wg.Wait() }

func (e *Engine) claim(ctx context.Context, id string) (Job, error) {
	tx, err := e.DB.BeginTx(ctx, nil)
	if err != nil {
		return Job{}, err
	}
	defer tx.Rollback()
	// Pending runtime recovery fences instance work except lifecycle, full recovery, save recovery, and read-only maintenance.
	j, err := scan(tx.QueryRowContext(ctx, "SELECT "+jobColumns+" FROM jobs j WHERE state='queued' AND available_at<=? AND (?='' OR j.id=?) AND NOT EXISTS(SELECT 1 FROM jobs r WHERE r.state='running' AND (r.instance_id=j.instance_id OR r.instance_id='' OR j.instance_id='')) AND (j.instance_id='' OR j.kind='backup_save_reconcile' OR NOT EXISTS(SELECT 1 FROM settings s WHERE s.key='backup-save-off:'||j.instance_id)) AND (j.instance_id='' OR j.kind IN ('start','stop','restart','recovery_runtime','restore_reconcile','backup_save_reconcile','retention','backup_verify','offsite_fetch') OR NOT EXISTS(SELECT 1 FROM settings s WHERE s.key='runtime-pending:'||j.instance_id)) ORDER BY priority DESC,created_at,rowid LIMIT 1", time.Now().Unix(), id, id))
	if err != nil {
		return j, err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE jobs SET state='running',started_at=?,attempts=attempts+1 WHERE id=?", time.Now().Unix(), j.ID); err != nil {
		return j, err
	}
	j.State = "running"
	j.Attempts++
	return j, tx.Commit()
}

// RunOne executes only the selected queued job. Offline callers must hold the panel process lock.
// Handler failures remain in the returned Job; claim or storage failures return an error.
func (e *Engine) RunOne(ctx context.Context, id string) (Job, error) {
	if !model.ValidID(id) {
		return Job{}, errors.New("invalid job identifier")
	}
	j, err := e.claim(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, errors.New("selected job is not queued and ready, or conflicts with a running job")
	}
	if err != nil {
		return Job{}, err
	}
	e.run(ctx, j)
	return e.Get(ctx, id)
}

func (e *Engine) worker(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		j, err := e.claim(ctx, "")
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) && ctx.Err() == nil {
				slog.Error("claim job", "error", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				continue
			case <-e.wake:
				continue
			}
		}
		e.run(ctx, j)
	}
}

func (e *Engine) run(ctx context.Context, j Job) {
	registration, ok := e.handlers[j.Kind]
	var result any
	var err error
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				err = fmt.Errorf("job failed unexpectedly; inspect panel logs")
				slog.Error("job panic", "job", j.ID, "panic", recovered)
			}
		}()
		if !ok {
			err = errors.New("job handler is unavailable")
			return
		}
		result, err = registration.run(ctx, &Task{Job: j, engine: e}, j.Payload)
	}()
	finishCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	awaitingVerification := errors.Is(err, ErrAwaitingVerification)
	state, message := "succeeded", ""
	if awaitingVerification {
		state = "interrupted"
	} else if err != nil {
		state = "failed"
		message = err.Error()
		if errors.Is(err, context.Canceled) {
			state = "cancelled"
		}
		if ctx.Err() != nil {
			state = "interrupted"
		}
	}
	if len(message) > 4096 {
		message = message[:4096]
	}
	if err != nil && !awaitingVerification && ctx.Err() == nil && !errors.Is(err, context.Canceled) && j.Attempts <= registration.retries {
		delay := min(1<<j.Attempts, 300)
		r, dbErr := e.DB.ExecContext(finishCtx, "UPDATE jobs SET state='queued',error=?,available_at=?,cancellable=1 WHERE id=? AND cancel_requested=0", message, time.Now().Add(time.Duration(delay)*time.Second).Unix(), j.ID)
		if dbErr != nil {
			slog.Error("retry job", "error", dbErr)
		} else if n, _ := r.RowsAffected(); n == 1 {
			e.signal()
			return
		}
		state = "cancelled"
	}
	b, encodeErr := json.Marshal(result)
	if encodeErr != nil {
		state = "failed"
		message = "could not encode job result"
		awaitingVerification = false
		b = []byte(`null`)
	}
	var finishedAt any = time.Now().Unix()
	if awaitingVerification {
		finishedAt = nil
	}
	_, dbErr := e.DB.ExecContext(finishCtx, "UPDATE jobs SET state=?,error=?,result=?,progress=CASE WHEN ?='succeeded' THEN 100 ELSE progress END,finished_at=? WHERE id=?", state, message, string(b), state, finishedAt, j.ID)
	if dbErr != nil {
		slog.Error("finish job", "job", j.ID, "error", dbErr)
	}
	e.signal()
}
