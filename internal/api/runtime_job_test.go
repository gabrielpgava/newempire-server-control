package api

import (
	"testing"

	"github.com/gabrielpgava/newempire-server-control/internal/jobs"
)

func TestRuntimeVerificationJobIsPresentedAsRecovering(t *testing.T) {
	job := jobs.Job{Kind: "runtime", State: "interrupted", Step: jobs.AwaitingVerificationStep, Cancellable: false}
	projected := jobForClient(job)
	if projected.State != "recovering" || projected.Cancellable {
		t.Fatalf("runtime verification was not presented as recoverable: %+v", projected)
	}
}
