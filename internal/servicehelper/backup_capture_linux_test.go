package servicehelper

import (
	"archive/tar"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"golang.org/x/sys/unix"
)

func TestBackupCaptureUsesPinnedRootAndRejectsUnsafeEntries(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("capture refuses root-owned tree entries")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "level.dat")
	if err := os.WriteFile(file, []byte("world"), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	uid := uint32(os.Getuid())
	var stream bytes.Buffer
	if err := streamCapturedTree(root, &stream, backups.Selection{Include: []string{"level.dat"}}, uid, uid); err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(&stream)
	h, err := tr.Next()
	if err != nil || h.Name != "level.dat" {
		t.Fatalf("first header: %v, %v", h, err)
	}
	got, err := io.ReadAll(tr)
	if err != nil || string(got) != "world" {
		t.Fatalf("captured %q, %v", got, err)
	}
	for name, makeLink := range map[string]func(string) error{
		"symlink":  func(name string) error { return os.Symlink(file, name) },
		"hardlink": func(name string) error { return os.Link(file, name) },
		"fifo":     func(name string) error { return unix.Mkfifo(name, 0600) },
	} {
		t.Run(name, func(t *testing.T) {
			if err := makeLink(filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
			if err := streamCapturedTree(root, io.Discard, backups.Selection{Include: []string{name}}, uid, uid); err == nil {
				t.Fatal("unsafe entry was captured")
			}
		})
	}
}
