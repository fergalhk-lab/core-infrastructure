package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The deployments directory is not at the top of the repository.
// The chart path in the ApplicationSet must still be relative to the repository root.
func TestRunPathsAreRelativeToWorkingDirectory(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "compute/deployments/meta.yaml"),
		"groups:\n  - name: mgmt\n    clusterSelector:\n      matchLabels:\n        k: v\n")
	write(t, filepath.Join(root, "compute/deployments/mgmt/app/config.yaml"),
		"name: app\nchart:\n  source: ../../../charts/app\n")
	write(t, filepath.Join(root, "compute/charts/app/Chart.yaml"), "name: app\n")
	out := t.TempDir()
	t.Chdir(root)

	if err := run("compute/deployments", out); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(out, "appsets", "mgmt-app.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "path: compute/charts/app\n") {
		t.Errorf("ApplicationSet does not contain %q:\n%s", "path: compute/charts/app", got)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
