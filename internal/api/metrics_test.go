package api

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

type metricStatusRuntime struct {
	Runtime
	status model.RuntimeStatus
}

func (r metricStatusRuntime) Status(context.Context, model.Instance) (model.RuntimeStatus, error) {
	return r.status, nil
}

func TestMetricsHistoryDoesNotSerializeUnavailableCountersAsZero(t *testing.T) {
	h := newHarness(t, nil)
	recordedAt := time.Now().Add(5 * time.Minute).Unix()
	reportedAt := recordedAt + 1
	if _, err := h.app.DB.Exec(
		"INSERT INTO metrics(instance_id,time,state,memory_bytes,cpu_seconds) VALUES(?,?,?,?,?)",
		h.instance.ID, recordedAt, "ready", 0, 0,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.DB.Exec(
		"INSERT INTO metrics(instance_id,time,state,memory_bytes,cpu_seconds,memory_available,cpu_available) VALUES(?,?,?,?,?,?,?)",
		h.instance.ID, reportedAt, "ready", 0, 0, true, true,
	); err != nil {
		t.Fatal(err)
	}
	response := h.request(t, "GET", "/instances/"+h.instance.ID+"/metrics", nil, &h.session, false)
	type sample struct {
		Time            int64    `json:"time"`
		MemoryBytes     *int64   `json:"memory_bytes"`
		CPUSeconds      *float64 `json:"cpu_seconds"`
		MemoryAvailable bool     `json:"memory_available"`
		CPUAvailable    bool     `json:"cpu_available"`
	}
	got := decodeResponse[[]sample](t, response, 200)
	var inserted *sample
	for index := range got {
		if got[index].Time == recordedAt {
			inserted = &got[index]
			break
		}
	}
	if inserted == nil || inserted.MemoryAvailable || inserted.CPUAvailable || inserted.MemoryBytes != nil || inserted.CPUSeconds != nil {
		encoded, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		t.Fatalf("unavailable metrics were serialized as measured values: %s", encoded)
	}
	var reported *sample
	for index := range got {
		if got[index].Time == reportedAt {
			reported = &got[index]
			break
		}
	}
	if reported == nil || !reported.MemoryAvailable || !reported.CPUAvailable ||
		reported.MemoryBytes == nil || *reported.MemoryBytes != 0 ||
		reported.CPUSeconds == nil || *reported.CPUSeconds != 0 {
		encoded, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		t.Fatalf("reported zero metrics were not preserved as measured values: %s", encoded)
	}
}

func TestMetricSamplingPreservesReliableZeroCounters(t *testing.T) {
	h := newHarness(t, nil)
	h.app.cancel()
	h.app.Jobs.Wait()
	h.app.wg.Wait()
	h.app.Runtime = metricStatusRuntime{
		Runtime: h.app.Runtime,
		status: model.RuntimeStatus{
			State: "running", Ready: true,
			MemoryAvailable: true, CPUAvailable: true,
		},
	}
	if err := h.app.sampleMetrics(t.Context(), time.Now()); err != nil {
		t.Fatal(err)
	}
	var memory int64
	var cpu float64
	var memoryAvailable, cpuAvailable bool
	if err := h.app.DB.QueryRowContext(t.Context(), "SELECT memory_bytes,cpu_seconds,memory_available,cpu_available FROM metrics WHERE instance_id=? ORDER BY time DESC LIMIT 1", h.instance.ID).Scan(&memory, &cpu, &memoryAvailable, &cpuAvailable); err != nil {
		t.Fatal(err)
	}
	if memory != 0 || cpu != 0 || !memoryAvailable || !cpuAvailable {
		t.Fatalf("reported zero counters lost their availability: %d %g %t %t", memory, cpu, memoryAvailable, cpuAvailable)
	}
}
