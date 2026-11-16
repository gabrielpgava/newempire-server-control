package database

import (
	"context"
	"database/sql"
	"net/url"
	"path/filepath"
	"strconv"
	"testing"
)

func TestMigration003PreservesLegacyMetricsAsUnavailable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "panel.db")
	u := &url.URL{Scheme: "file", Path: path}
	legacy, err := sql.Open("sqlite", u.String())
	if err != nil {
		t.Fatal(err)
	}
	for version, name := range []string{"001_initial.sql", "002_instance_archives.sql"} {
		body, err := migrations.ReadFile("migrations/" + name)
		if err != nil {
			legacy.Close()
			t.Fatal(err)
		}
		if _, err := legacy.ExecContext(ctx, string(body)); err != nil {
			legacy.Close()
			t.Fatal(err)
		}
		if _, err := legacy.ExecContext(ctx, "PRAGMA user_version="+strconv.Itoa(version+1)); err != nil {
			legacy.Close()
			t.Fatal(err)
		}
	}
	instanceID := "0123456789abcdef0123456789abcdef"
	if _, err := legacy.ExecContext(ctx, "INSERT INTO instances(id,name,root,port,rcon_port,data,secret) VALUES(?,?,?,?,?,?,?)", instanceID, "Existing world", "/srv/instances/"+instanceID, 25565, 25575, "{}", []byte{1}); err != nil {
		legacy.Close()
		t.Fatal(err)
	}
	if _, err := legacy.ExecContext(ctx, "INSERT INTO metrics(instance_id,time,state,memory_bytes,cpu_seconds) VALUES(?,?,?,?,?)", instanceID, 1_800_000_000, "ready", 0, 0); err != nil {
		legacy.Close()
		t.Fatal(err)
	}
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}

	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var version int
	if err := store.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil || version != 3 {
		t.Fatalf("schema version=%d err=%v", version, err)
	}
	var memory int64
	var cpu float64
	var memoryAvailable, cpuAvailable bool
	if err := store.QueryRowContext(ctx, "SELECT memory_bytes,cpu_seconds,memory_available,cpu_available FROM metrics WHERE instance_id=?", instanceID).Scan(&memory, &cpu, &memoryAvailable, &cpuAvailable); err != nil {
		t.Fatal(err)
	}
	if memory != 0 || cpu != 0 || memoryAvailable || cpuAvailable {
		t.Fatalf("legacy metrics lost their values or were marked reliable: %d %g %t %t", memory, cpu, memoryAvailable, cpuAvailable)
	}
	if err := store.Integrity(ctx); err != nil {
		t.Fatal(err)
	}
}
