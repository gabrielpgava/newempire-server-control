package servicehelper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func protectRCON(ctx context.Context, r runner, i model.Instance) error {
	table := "nec_" + i.ID
	args := []string{"--numeric", "--json", "list", "table", "inet", table}
	data, err := r.run(ctx, nft, nil, args...)
	if err != nil {
		batch := fmt.Sprintf("add table inet %s\nadd chain inet %s rcon { type filter hook input priority -150; policy accept; }\nadd rule inet %s rcon iifname != \"lo\" tcp dport %d drop\n", table, table, table, i.RCONPort)
		if _, err := r.run(ctx, nft, []byte(batch), "--file", "-"); err != nil {
			return errors.New("cannot install RCON ingress protection; instance was not started")
		}
		data, err = r.run(ctx, nft, nil, args...)
	}
	if err != nil || !validFirewall(data, table, i.RCONPort) {
		return errors.New("RCON ingress protection verification failed; instance was not started")
	}
	return nil
}

func validFirewall(data []byte, table string, port int) bool {
	var doc struct {
		NFTables []map[string]json.RawMessage `json:"nftables"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return false
	}
	wantJSON := fmt.Sprintf(`[{"match":{"op":"!=","left":{"meta":{"key":"iifname"}},"right":"lo"}},{"match":{"op":"==","left":{"payload":{"protocol":"tcp","field":"dport"}},"right":%d}},{"drop":null}]`, port)
	var want any
	_ = json.Unmarshal([]byte(wantJSON), &want)
	counts := firewallCounts{}
	for _, entry := range doc.NFTables {
		kind, object, ok := parseFirewallEntry(entry)
		if !ok {
			return false
		}
		if kind == "metainfo" {
			continue
		}
		if !counts.add(kind) || !validFirewallObject(kind, object, table, want) {
			return false
		}
	}
	return counts.table == 1 && counts.chain == 1 && counts.rule == 1
}

type firewallCounts struct{ table, chain, rule int }

func (c *firewallCounts) add(kind string) bool {
	switch kind {
	case "table":
		c.table++
	case "chain":
		c.chain++
	case "rule":
		c.rule++
	default:
		return false
	}
	return true
}

func parseFirewallEntry(entry map[string]json.RawMessage) (string, map[string]any, bool) {
	if len(entry) != 1 {
		return "", nil, false
	}
	for kind, raw := range entry {
		if kind == "metainfo" {
			return kind, nil, true
		}
		var object map[string]any
		if err := json.Unmarshal(raw, &object); err != nil || object["family"] != "inet" {
			return kind, nil, false
		}
		return kind, object, true
	}
	return "", nil, false
}

func validFirewallObject(kind string, object map[string]any, table string, want any) bool {
	switch kind {
	case "table":
		return object["name"] == table && object["flags"] == nil
	case "chain":
		return validRCONChain(object, table)
	case "rule":
		return object["table"] == table && object["chain"] == "rcon" && reflect.DeepEqual(object["expr"], want)
	default:
		return false
	}
}

func validRCONChain(object map[string]any, table string) bool {
	return object["table"] == table && object["name"] == "rcon" && object["type"] == "filter" && object["hook"] == "input" && object["prio"] == float64(-150) && object["policy"] == "accept"
}
