package modrinth

import (
	"context"
	"testing"
)

func TestSnapshotAndOpenRealDirRejectUnsafeDirectories(t *testing.T) {
	root := testRoot(t)
	if err := root.Mkdir("target", 0750); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile("not-a-directory", []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := root.Symlink("target", "directory-link"); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"directory-link", "not-a-directory"} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := snapshot(context.Background(), root, name); err == nil {
				t.Fatalf("snapshot accepted unsafe directory %q", name)
			}
			if opened, err := OpenRealDir(root, name); err == nil {
				opened.Close()
				t.Fatalf("OpenRealDir accepted unsafe directory %q", name)
			}
		})
	}
}

func TestVerifyRealDirRejectsReplacement(t *testing.T) {
	root := testRoot(t)
	if err := root.Mkdir("content", 0750); err != nil {
		t.Fatal(err)
	}
	original, err := root.Lstat("content")
	if err != nil {
		t.Fatal(err)
	}
	if err := root.Rename("content", "original-content"); err != nil {
		t.Fatal(err)
	}
	if err := root.Mkdir("content", 0750); err != nil {
		t.Fatal(err)
	}
	replacement, err := root.OpenRoot("content")
	if err != nil {
		t.Fatal(err)
	}
	defer replacement.Close()

	if err := verifyRealDir(replacement, original); err == nil {
		t.Fatal("accepted a directory replacement after Lstat")
	}
}
