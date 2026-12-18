package modrinth

import (
	"strings"
	"testing"
)

func TestPlanChecksDependenciesAgainstUnmanagedMods(t *testing.T) {
	tests := []struct {
		name                 string
		selectedDependencies []Dependency
		externalDependencies []Dependency
		removeSelected       bool
		pinSelected          bool
		includeSecondVersion bool
		wantBlocker          string
	}{
		{
			name:                 "selected project rejects an incompatible unmanaged mod",
			selectedDependencies: []Dependency{{ProjectID: "B", Type: "incompatible"}},
			wantBlocker:          "project A is incompatible with unmanaged project B",
		},
		{
			name:                 "unmanaged project rejects a selected incompatible mod",
			externalDependencies: []Dependency{{ProjectID: "A", Type: "incompatible"}},
			wantBlocker:          "unmanaged project B is incompatible with A",
		},
		{
			name:                 "unmanaged project cannot require a removed mod",
			externalDependencies: []Dependency{{ProjectID: "A", Type: "required"}},
			removeSelected:       true,
			wantBlocker:          "unmanaged project B requires removed project A",
		},
		{
			name:                 "unmanaged project cannot require another selected version",
			externalDependencies: []Dependency{{ProjectID: "A", VersionID: "a2", Type: "required"}},
			pinSelected:          true,
			includeSecondVersion: true,
			wantBlocker:          "unmanaged project B requires exact dependency A / a2",
		},
		{
			name:                 "optional unmanaged dependency does not block the plan",
			externalDependencies: []Dependency{{ProjectID: "A", VersionID: "a2", Type: "optional"}},
			pinSelected:          true,
			includeSecondVersion: true,
		},
		{
			name:                 "unmanaged dependency with mismatched identity fails closed",
			externalDependencies: []Dependency{{ProjectID: "A", VersionID: "b1", Type: "required"}},
			wantBlocker:          "dependency project/version identity mismatch",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			catalog := newCatalog()
			selected := catalog.add("A", "a1", "managed-a")
			external := catalog.add("B", "b1", "unmanaged-b")
			if test.includeSecondVersion {
				catalog.add("A", "a2", "managed-a-v2")
			}
			selected.Dependencies = test.selectedDependencies
			external.Dependencies = test.externalDependencies
			catalog.versions[selected.ID] = selected
			catalog.versions[external.ID] = external

			root := testRoot(t)
			installFixture(t, root, catalog, selected)
			externalPath := "mods/" + external.Files[0].Filename
			put(t, root, externalPath, catalog.jars[external.Files[0].URL])
			before, err := root.ReadFile(externalPath)
			if err != nil {
				t.Fatal(err)
			}

			request := Request{Target: testTarget}
			switch {
			case test.removeSelected:
				request.Remove = []string{"A"}
			case test.pinSelected:
				request.Policy = &Policy{Pins: map[string]string{"A": "a1"}}
			default:
				request.Projects = []string{"A"}
			}
			plan := mustPlan(t, NewService(catalog.client(t)), root, request)
			if test.wantBlocker == "" {
				if len(plan.Blockers) != 0 {
					t.Fatalf("optional unmanaged dependency blocked the plan: %v", plan.Blockers)
				}
			} else if !strings.Contains(strings.Join(plan.Blockers, "\n"), test.wantBlocker) {
				t.Fatalf("plan blockers %v do not explain %q", plan.Blockers, test.wantBlocker)
			}

			after, err := root.ReadFile(externalPath)
			if err != nil {
				t.Fatal(err)
			}
			if string(after) != string(before) {
				t.Fatal("planning changed the unmanaged mod")
			}
		})
	}
}
