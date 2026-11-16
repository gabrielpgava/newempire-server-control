package modrinth

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestFabricVersionRanges(t *testing.T) {
	tests := []struct {
		name    string
		version string
		range_  string
		want    bool
	}{
		{"conjunction", "0.15.4", ">=0.15.0 <0.16.0", true},
		{"tilde-in-range", "0.15.9", "~0.15.0", true},
		{"tilde-next-minor", "0.16.0", "~0.15.0", false},
		{"caret-next-major", "0.16.0", "^0.15.0", true},
		{"wildcard", "0.16.3", "0.16.x", true},
		{"or-alternative", "0.16.0", "0.14.0 || 0.16.0", true},
		{"prerelease-window", "26.2-rc.1", ">26.2- <26.2", true},
		{"stable-outside-prerelease-window", "26.2", ">26.2- <26.2", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := fabricVersionMatches(test.version, test.range_)
			if err != nil || got != test.want {
				t.Fatalf("version %q in range %q = %t, %v; want %t", test.version, test.range_, got, err, test.want)
			}
		})
	}
	if _, err := fabricVersionMatches("0.15.0", "!=0.14.0"); err == nil {
		t.Fatal("unsupported version operator was accepted")
	}
}

func TestVerifyFabricArtifactEnforcesEmbeddedLoaderConstraints(t *testing.T) {
	for _, test := range []struct {
		name      string
		version   string
		range_    string
		wantError bool
	}{
		{name: "compatible", version: "0.16.1", range_: ">=0.15.0"},
		{name: "incompatible", version: "0.14.9", range_: ">=0.15.0", wantError: true},
		{name: "unconstrained test target", version: "test-loader", range_: "*"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := testRoot(t)
			if err := root.WriteFile("candidate.jar", testModJAR("payload", test.range_), 0600); err != nil {
				t.Fatal(err)
			}
			target := Target{MinecraftVersion: "test-game", Loader: "fabric", LoaderVersion: test.version}
			err := VerifyFabricArtifact(context.Background(), root, "candidate.jar", target)
			if (err != nil) != test.wantError {
				t.Fatalf("artifact loader validation error = %v, want error %t", err, test.wantError)
			}
		})
	}
	root := testRoot(t)
	if err := root.WriteFile("not-a-jar.jar", []byte("not a JAR"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFabricArtifact(context.Background(), root, "not-a-jar.jar", Target{MinecraftVersion: "test-game", Loader: "fabric", LoaderVersion: "0.16.1"}); err == nil || errors.Is(err, os.ErrNotExist) {
		t.Fatalf("artifact without Fabric metadata was accepted: %v", err)
	}
}
