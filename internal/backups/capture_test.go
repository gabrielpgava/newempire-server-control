package backups

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"testing"
)

func TestCapturedBackupRequiresCompleteSuccessfulStream(t *testing.T) {
	var stream bytes.Buffer
	tw := tar.NewWriter(&stream)
	if err := tw.WriteHeader(&tar.Header{Name: "level.dat", Mode: 0600, Size: 5}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte("world")); err != nil {
		t.Fatal(err)
	}
	if err := tw.WriteHeader(&tar.Header{Name: CaptureEnd, Mode: 0600}); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		data []byte
		exit error
	}{
		{"success", stream.Bytes(), nil},
		{"truncated", stream.Bytes()[:514], nil},
		{"missing completion", stream.Bytes()[:1024], nil},
		{"worker failed", stream.Bytes(), errors.New("worker failed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, format := range []Format{ZIP, TARZSTD} {
				dir := t.TempDir()
				root, err := os.OpenRoot(dir)
				if err != nil {
					t.Fatal(err)
				}
				defer root.Close()
				b, err := CreateCaptured(context.Background(), root, format, Selection{Include: []string{"level.dat"}}, nil, func(consume func(io.Reader) error) error {
					return errors.Join(consume(bytes.NewReader(tc.data)), tc.exit)
				})
				entries, listErr := os.ReadDir(dir)
				if tc.name == "success" {
					if err != nil || b.Bytes <= 0 || listErr != nil || len(entries) != 2 {
						t.Fatalf("backup=%+v err=%v files=%v listErr=%v", b, err, entries, listErr)
					}
				} else if err == nil || listErr != nil || len(entries) != 0 {
					t.Fatalf("wanted error and no files, got err=%v files=%v listErr=%v", err, entries, listErr)
				}
			}
		})
	}
}
