package render

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fergalhk-lab/core-infrastructure/util/render-chart/config"
	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/meta"
)

const chartConfig = "name: app-a\nchart:\n  source: ./local\n"

var group = meta.Group{
	Name:            "mgmt",
	ClusterSelector: map[string]any{"matchLabels": map[string]any{"k": "v"}},
}

func fakeChart(_ *config.Config, w io.Writer) error {
	_, err := io.WriteString(w, "kind: Fake\n")
	return err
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

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestGroup_WritesAppSetAndManifest(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()
	write(t, filepath.Join(dep, "mgmt", "charts", "app-a.yaml"), chartConfig)

	if err := Group(dep, out, group, fakeChart); err != nil {
		t.Fatal(err)
	}

	appset, err := os.ReadFile(filepath.Join(out, "appsets", "mgmt.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(appset), "kind: ApplicationSet") {
		t.Errorf("appset missing kind: %s", appset)
	}

	got, err := os.ReadFile(filepath.Join(out, "groups", "mgmt", "app-a", "manifest.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	want := "apiVersion: v1\nkind: Namespace\nmetadata:\n  name: app-a\n  annotations:\n    argocd.argoproj.io/sync-options: Prune=false\n---\nkind: Fake\n"
	if string(got) != want {
		t.Errorf("manifest = %q, want %q", got, want)
	}
}

func TestGroup_NoGroupDirectory(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()

	if err := Group(dep, out, group, fakeChart); err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(out, "appsets", "mgmt.yaml")) {
		t.Error("appset not written")
	}
	if exists(filepath.Join(out, "groups")) {
		t.Error("groups directory should not exist")
	}
}

func TestGroup_NoChartsDirectory(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(dep, "mgmt"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := Group(dep, out, group, fakeChart); err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(out, "appsets", "mgmt.yaml")) {
		t.Error("appset not written")
	}
}

func TestGroup_PermitsNonYamlFile(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()
	write(t, filepath.Join(dep, "mgmt", "charts", "app-a.yml"), chartConfig)

	err := Group(dep, out, group, fakeChart)
	if err != nil {
		t.Errorf("expected no error, got err=%v", err)
	}
}

func TestGroup_RejectsDirectoryInCharts(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(dep, "mgmt", "charts", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}

	err := Group(dep, out, group, fakeChart)
	if err == nil || !strings.Contains(err.Error(), "sub") {
		t.Errorf("err = %v, want error naming sub", err)
	}
}

func TestGroup_ChartFuncError(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()
	write(t, filepath.Join(dep, "mgmt", "charts", "app-a.yaml"), chartConfig)
	boom := errors.New("boom")

	err := Group(dep, out, group, func(*config.Config, io.Writer) error { return boom })
	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want wrapped boom", err)
	}
}
