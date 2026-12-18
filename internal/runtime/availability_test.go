package runtime

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestStatusMarksMeasurementsUnavailableWhenSystemdCannotReportThem(t *testing.T) {
	for _, tc := range []struct {
		name        string
		output      string
		clock       float64
		memoryReady bool
		cpuReady    bool
		uptimeReady bool
		memory      uint64
		cpu         float64
		uptime      float64
	}{
		{
			name:        "reported zero values remain available",
			output:      strings.ReplaceAll(strings.ReplaceAll(activeStatus, "MemoryCurrent=2048", "MemoryCurrent=0"), "CPUUsageNSec=3000000000", "CPUUsageNSec=0"),
			clock:       30,
			memoryReady: true,
			cpuReady:    true,
			uptimeReady: true,
			uptime:      20,
		},
		{
			name:        "systemd marks missing counters unavailable",
			output:      strings.ReplaceAll(strings.ReplaceAll(activeStatus, "MemoryCurrent=2048", "MemoryCurrent=[not set]"), "CPUUsageNSec=3000000000", "CPUUsageNSec=18446744073709551615"),
			clock:       30,
			memoryReady: false,
			cpuReady:    false,
			uptimeReady: true,
			memory:      0,
			cpu:         0,
			uptime:      20,
		},
		{
			name:        "missing process start time leaves uptime unavailable",
			output:      strings.Replace(activeStatus, "ExecMainStartTimestampMonotonic=10000000", "ExecMainStartTimestampMonotonic=0", 1),
			clock:       30,
			memoryReady: true,
			cpuReady:    true,
			uptimeReady: false,
			memory:      2048,
			cpu:         3,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			systemd := testSystemd()
			systemd.clock = func() (float64, error) { return tc.clock, nil }
			systemd.run = func(context.Context, string, ...string) ([]byte, error) {
				return []byte(tc.output), nil
			}
			status, err := systemd.Status(t.Context(), testInstance())
			if err != nil {
				t.Fatal(err)
			}

			encoded, err := json.Marshal(status)
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				MemoryAvailable *bool   `json:"memory_available"`
				CPUAvailable    *bool   `json:"cpu_available"`
				UptimeAvailable *bool   `json:"uptime_available"`
				MemoryBytes     uint64  `json:"memory_bytes"`
				CPUSeconds      float64 `json:"cpu_seconds"`
				UptimeSeconds   float64 `json:"uptime_seconds"`
			}
			if err := json.Unmarshal(encoded, &got); err != nil {
				t.Fatal(err)
			}
			if got.MemoryAvailable == nil || *got.MemoryAvailable != tc.memoryReady ||
				got.CPUAvailable == nil || *got.CPUAvailable != tc.cpuReady ||
				got.UptimeAvailable == nil || *got.UptimeAvailable != tc.uptimeReady {
				t.Fatalf("availability flags missing or incorrect: %s", encoded)
			}
			if got.MemoryBytes != tc.memory || got.CPUSeconds != tc.cpu || got.UptimeSeconds != tc.uptime {
				t.Fatalf("measurements = %d bytes, %g CPU seconds, %g uptime seconds; want %d, %g, %g",
					got.MemoryBytes, got.CPUSeconds, got.UptimeSeconds, tc.memory, tc.cpu, tc.uptime)
			}
		})
	}
}
