package jobs

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/database"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func TestIndependentInstanceJobsRunConcurrently(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "panel.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	engine := New(db)
	started := make(chan string, 2)
	release := make(chan struct{})
	engine.Register("work", 0, func(ctx context.Context, task *Task, _ json.RawMessage) (any, error) {
		started <- task.Job.InstanceID
		select {
		case <-release:
			return map[string]bool{"complete": true}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := engine.Start(ctx, 2); err != nil {
		t.Fatal(err)
	}
	firstID, secondID := model.NewID(), model.NewID()
	first, err := engine.Enqueue(ctx, firstID, "work", nil, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	second, err := engine.Enqueue(ctx, secondID, "work", nil, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	running := map[string]bool{}
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for len(running) != 2 {
		select {
		case id := <-started:
			running[id] = true
		case <-timer.C:
			t.Fatalf("independent jobs did not overlap: %v", running)
		}
	}
	if !running[firstID] || !running[secondID] {
		t.Fatalf("started jobs belong to the wrong instances: %v", running)
	}
	draining := true
	for draining {
		select {
		case <-engine.Events:
		default:
			draining = false
		}
	}
	close(release)
	finishedTimer := time.NewTimer(5 * time.Second)
	defer finishedTimer.Stop()
	for {
		firstJob, firstErr := engine.Get(context.Background(), first.ID)
		secondJob, secondErr := engine.Get(context.Background(), second.ID)
		if firstErr != nil || secondErr != nil {
			t.Fatalf("could not read final job states: %v %v", firstErr, secondErr)
		}
		if firstJob.State == "succeeded" && secondJob.State == "succeeded" {
			break
		}
		select {
		case <-engine.Events:
		case <-finishedTimer.C:
			t.Fatalf("independent jobs did not finish after release: %s %s", firstJob.State, secondJob.State)
		}
	}
	cancel()
	engine.Wait()
	for _, id := range []string{first.ID, second.ID} {
		job, err := engine.Get(context.Background(), id)
		if err != nil || job.State != "succeeded" {
			t.Fatalf("independent job %s did not finish successfully: %+v %v", id, job, err)
		}
	}
}
