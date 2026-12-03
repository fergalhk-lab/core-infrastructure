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

	if err := Group(dep, out, group, fakeChart, map[string]string{}); err != nil {
		t.Fatal(err)
	}

	appset, err := os.ReadFile(filepath.Join(out, "appsets", "mgmt-app-a.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"kind: ApplicationSet", "name: mgmt-app-a", "path: groups/mgmt/app-a/app-a"} {
		if !strings.Contains(string(appset), want) {
			t.Errorf("appset missing %q: %s", want, appset)
		}
	}
	if exists(filepath.Join(out, "appsets", "mgmt.yaml")) {
		t.Error("group appset should not exist")
	}

	got, err := os.ReadFile(filepath.Join(out, "groups", "mgmt", "app-a", "app-a", "manifest.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	want := "kind: Fake\n"
	if string(got) != want {
		t.Errorf("manifest = %q, want %q", got, want)
	}
}

func TestGroup_NoGroupDirectory(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()

	if err := Group(dep, out, group, fakeChart, map[string]string{}); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(out, "appsets")) {
		t.Error("appsets directory should not exist")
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

	if err := Group(dep, out, group, fakeChart, map[string]string{}); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(out, "appsets")) {
		t.Error("appsets directory should not exist")
	}
}

func TestGroup_PermitsNonYamlFile(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()
	write(t, filepath.Join(dep, "mgmt", "charts", "app-a.yml"), chartConfig)

	err := Group(dep, out, group, fakeChart, map[string]string{})
	if err != nil {
		t.Errorf("expected no error, got err=%v", err)
	}
}

func TestGroup_RejectsDirectoryInCharts(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(dep, "mgmt", "charts", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}

	err := Group(dep, out, group, fakeChart, map[string]string{})
	if err == nil || !strings.Contains(err.Error(), "sub") {
		t.Errorf("err = %v, want error naming sub", err)
	}
}

func TestGroup_ChartFuncError(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()
	write(t, filepath.Join(dep, "mgmt", "charts", "app-a.yaml"), chartConfig)
	boom := errors.New("boom")

	err := Group(dep, out, group, func(*config.Config, io.Writer) error { return boom }, map[string]string{})
	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want wrapped boom", err)
	}
}

func TestGroup_SharedNamespace(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()
	for _, app := range []string{"app-a", "app-b"} {
		write(t, filepath.Join(dep, "mgmt", "charts", app+".yaml"),
			"name: "+app+"\nnamespace: shared\nchart:\n  source: ./local\n")
	}
	if err := Group(dep, out, group, fakeChart, map[string]string{}); err != nil {
		t.Fatal(err)
	}
	for _, app := range []string{"app-a", "app-b"} {
		got, err := os.ReadFile(filepath.Join(out, "groups", "mgmt", "shared", app, "manifest.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "kind: Fake\n" {
			t.Errorf("%s manifest = %q", app, got)
		}
	}
	got, err := os.ReadFile(filepath.Join(out, "appsets", "mgmt-app-a.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"path: groups/mgmt/shared/app-a", "namespace: shared"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("appset missing %q: %s", want, got)
		}
	}
	if exists(filepath.Join(out, "groups", "mgmt", "app-a")) {
		t.Error("found a directory at the old path groups/mgmt/app-a")
	}
}

func TestGroup_PruneFalse(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()
	write(t, filepath.Join(dep, "mgmt", "charts", "app-a.yaml"), chartConfig+"syncOptions:\n  prune: false\n")
	if err := Group(dep, out, group, fakeChart, map[string]string{}); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(out, "appsets", "mgmt-app-a.yaml"))
	if !strings.Contains(string(got), "prune: false") {
		t.Errorf("appset does not disable prune: %s", got)
	}
}

func TestGroup_RespectIgnoreDifferences(t *testing.T) {
	cases := map[string]bool{
		"": false,
		"syncOptions:\n  respectIgnoreDifferences: true\n": true,
	}
	for extra, want := range cases {
		dep, out := t.TempDir(), t.TempDir()
		write(t, filepath.Join(dep, "mgmt", "charts", "app-a.yaml"), chartConfig+extra)
		if err := Group(dep, out, group, fakeChart, map[string]string{}); err != nil {
			t.Fatal(err)
		}
		got, _ := os.ReadFile(filepath.Join(out, "appsets", "mgmt-app-a.yaml"))
		if strings.Contains(string(got), "RespectIgnoreDifferences=true") != want {
			t.Errorf("config %q: want RespectIgnoreDifferences=%v in appset: %s", extra, want, got)
		}
	}
}

func TestGroup_DuplicateAppSetName(t *testing.T) {
	dep, out := t.TempDir(), t.TempDir()
	write(t, filepath.Join(dep, "a-b", "charts", "c.yaml"), "name: c\nchart:\n  source: ./local\n")
	write(t, filepath.Join(dep, "a", "charts", "b-c.yaml"), "name: b-c\nchart:\n  source: ./local\n")
	seen := map[string]string{}
	sel := group.ClusterSelector
	if err := Group(dep, out, meta.Group{Name: "a-b", ClusterSelector: sel}, fakeChart, seen); err != nil {
		t.Fatal(err)
	}
	err := Group(dep, out, meta.Group{Name: "a", ClusterSelector: sel}, fakeChart, seen)
	if err == nil {
		t.Fatal("expected an error for the duplicate ApplicationSet name")
	}
	for _, want := range []string{"a-b-c", "a-b/c", "a/b-c"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want it to name %q", err, want)
		}
	}
	if exists(filepath.Join(out, "groups", "a", "b-c", "b-c", "manifest.yaml")) {
		t.Error("manifest of the second app was written, want the check to run before the render")
	}
}
