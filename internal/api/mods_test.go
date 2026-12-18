package api

import (
	"strings"
	"testing"

	"github.com/gabrielpgava/newempire-server-control/internal/modrinth"
)

func TestModsDistinguishesLocallyChangedManagedFiles(t *testing.T) {
	h := newHarness(t, fixtureContent(t))
	installContent(t, h)
	root, err := h.app.Instances.OpenRoot(h.instance.Root)
	if err != nil {
		t.Fatal(err)
	}
	lock, err := modrinth.LoadLock(root)
	if err != nil || len(lock.Files) != 1 {
		t.Fatalf("expected one managed mod: %+v %v", lock.Files, err)
	}
	filename := lock.Files[0].Filename
	if err := root.WriteFile("mods/"+filename, []byte("local edit"), 0660); err != nil {
		t.Fatal(err)
	}
	if err := root.Close(); err != nil {
		t.Fatal(err)
	}

	rows := decodeResponse[[]struct {
		Filename       string `json:"filename"`
		LocallyChanged bool   `json:"locally_changed"`
		Managed        bool   `json:"managed"`
		ProjectID      string `json:"project_id"`
		VersionID      string `json:"version_id"`
		Reason         string `json:"reason"`
	}](t, h.request(t, "GET", "/instances/"+h.instance.ID+"/mods", nil, &h.session, false), 200)

	for _, row := range rows {
		if row.Filename != filename {
			continue
		}
		if !row.LocallyChanged || row.Managed || row.ProjectID != "" || row.VersionID != "" || !strings.Contains(row.Reason, "Locally changed") {
			t.Fatalf("changed managed mod was not clearly preserved: %+v", row)
		}
		return
	}
	t.Fatalf("changed managed mod %q was not returned", filename)
}
