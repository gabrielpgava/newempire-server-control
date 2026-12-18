package runtime

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func parseStatus(data []byte) (model.RuntimeStatus, float64, error) {
	status := model.RuntimeStatus{State: "unknown", Players: []string{}}
	fields := make(map[string]string)
	if len(data) > 64<<10 || !utf8.Valid(data) {
		return status, 0, errors.New("invalid systemd status output")
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok || key == "" {
			return status, 0, errors.New("malformed systemd status output")
		}
		if _, duplicate := fields[key]; duplicate {
			return status, 0, errors.New("duplicate systemd status field")
		}
		fields[key] = value
	}
	for _, key := range []string{"ActiveState", "SubState", "MainPID", "ExecMainStartTimestampMonotonic", "MemoryCurrent", "CPUUsageNSec"} {
		if _, exists := fields[key]; !exists {
			return status, 0, fmt.Errorf("missing systemd status field %s", key)
		}
	}
	pid, err := strconv.ParseUint(fields["MainPID"], 10, 31)
	if err != nil {
		return status, 0, errors.New("invalid systemd PID")
	}
	start, err := strconv.ParseUint(fields["ExecMainStartTimestampMonotonic"], 10, 64)
	if err != nil {
		return status, 0, errors.New("invalid systemd process start timestamp")
	}
	metrics := make([]uint64, 2)
	available := [2]bool{}
	for i, key := range []string{"MemoryCurrent", "CPUUsageNSec"} {
		if fields[key] == "[not set]" || fields[key] == "18446744073709551615" {
			continue
		}
		metrics[i], err = strconv.ParseUint(fields[key], 10, 64)
		if err != nil {
			return status, 0, fmt.Errorf("invalid systemd %s accounting", key)
		}
		available[i] = true
	}
	status.PID = int(pid)
	status.MemoryBytes = metrics[0]
	status.MemoryAvailable = available[0]
	status.CPUSeconds = float64(metrics[1]) / 1e9
	status.CPUAvailable = available[1]
	switch fields["ActiveState"] {
	case "active":
		status.State = "unhealthy"
		status.Detail = "Unit is active without a running server process"
		if fields["SubState"] == "running" && pid > 0 && start > 0 {
			status.State, status.Detail = "running", ""
		}
	case "inactive":
		status.State = "stopped"
	case "failed":
		status.State = "failed"
	case "activating", "reloading":
		status.State = "starting"
	case "deactivating":
		status.State = "stopping"
	default:
		status.Detail = "Unrecognized systemd unit state"
	}
	return status, float64(start) / 1e6, nil
}

var playerListPattern = regexp.MustCompile(`^There are ([0-9]+) of a max of ([0-9]+) players online:[ ]?(.*)$`)
var playerNamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{1,16}$`)

func parsePlayers(response string) ([]string, error) {
	match := playerListPattern.FindStringSubmatch(strings.TrimSpace(response))
	if match == nil {
		return nil, errors.New("invalid Minecraft player list")
	}
	count, err := strconv.ParseUint(match[1], 10, 32)
	maximum, maxErr := strconv.ParseUint(match[2], 10, 32)
	if err != nil || maxErr != nil || maximum == 0 || count > maximum || count > 100000 {
		return nil, errors.New("invalid Minecraft player count")
	}
	players := []string{}
	if match[3] != "" {
		players = strings.Split(match[3], ", ")
	}
	if uint64(len(players)) != count {
		return nil, errors.New("Minecraft player count does not match names")
	}
	seen := make(map[string]bool, len(players))
	for _, player := range players {
		if !playerNamePattern.MatchString(player) || seen[player] {
			return nil, errors.New("invalid or duplicate Minecraft player name")
		}
		seen[player] = true
	}
	return players, nil
}
