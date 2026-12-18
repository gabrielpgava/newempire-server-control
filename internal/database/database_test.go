package database

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestMigrationsAndConsistentSnapshot(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "panel.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Integrity(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Exec("INSERT INTO settings(key,value) VALUES('sample','{\"value\":1}')"); err != nil {
		t.Fatal(err)
	}
	copy := filepath.Join(dir, "snapshot.db")
	if err := s.Snapshot(ctx, copy); err != nil {
		t.Fatal(err)
	}
	other, err := Open(copy)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	var count int
	if err := other.QueryRow("SELECT count(*) FROM settings").Scan(&count); err != nil || count != 1 {
		t.Fatalf("snapshot count=%d err=%v", count, err)
	}
	if info, err := os.Stat(copy); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("snapshot permissions: %v", err)
	}
	if _, err := s.Exec("INSERT INTO sessions VALUES('x','missing','csrf',1)"); err == nil {
		t.Fatal("foreign key was not enforced")
	}
	if err := s.Snapshot(ctx, copy); err == nil {
		t.Fatal("overwrote existing snapshot")
	}
}

func TestMigration002PreservesExistingInstancesAndBlocksArchivedJobs(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "panel.db")
	u := &url.URL{Scheme: "file", Path: path}
	legacy, err := sql.Open("sqlite", u.String())
	if err != nil {
		t.Fatal(err)
	}
	initial, err := migrations.ReadFile("migrations/001_initial.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.ExecContext(ctx, string(initial)); err != nil {
		legacy.Close()
		t.Fatal(err)
	}
	if _, err := legacy.ExecContext(ctx, "PRAGMA user_version=1"); err != nil {
		legacy.Close()
		t.Fatal(err)
	}
	instanceID := "0123456789abcdef0123456789abcdef"
	if _, err := legacy.ExecContext(ctx, "INSERT INTO instances(id,name,root,port,rcon_port,data,secret) VALUES(?,?,?,?,?,?,?)", instanceID, "Existing world", "/srv/instances/"+instanceID, 25565, 25575, "{}", []byte{1}); err != nil {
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
	if err := store.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil || version != SchemaVersion {
		t.Fatalf("schema version=%d err=%v", version, err)
	}
	var archivedAt sql.NullInt64
	if err := store.QueryRowContext(ctx, "SELECT archived_at FROM instances WHERE id=?", instanceID).Scan(&archivedAt); err != nil || archivedAt.Valid {
		t.Fatalf("existing instance did not remain active after migration: %+v err=%v", archivedAt, err)
	}
	if _, err := store.ExecContext(ctx, "UPDATE instances SET archived_at=? WHERE id=?", 1_800_000_000, instanceID); err != nil {
		t.Fatal(err)
	}
	_, err = store.ExecContext(ctx, "INSERT INTO jobs(id,instance_id,kind,payload,state,created_at) VALUES(?,?,?,?,?,?)", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", instanceID, "start", "{}", "queued", 1)
	if err == nil {
		t.Fatal("migration allowed new work for an archived instance")
	}
	if _, err := store.ExecContext(ctx, "INSERT INTO jobs(id,instance_id,kind,payload,state,created_at) VALUES(?,?,?,?,?,?)", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", instanceID, "instance_restore", "{}", "queued", 1); err != nil {
		t.Fatalf("migration blocked the restore job: %v", err)
	}
}

func TestRejectFutureSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panel.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Exec("PRAGMA user_version=100"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if newer, err := Open(path); err == nil {
		newer.Close()
		t.Fatal("accepted a future schema")
	}
}
