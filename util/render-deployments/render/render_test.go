package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/meta"
)

const testRevision = "abc123"

var group = meta.Group{
	Name:            "mgmt",
	ClusterSelector: map[string]any{"matchLabels": map[string]any{"k": "v"}},
}

// repo holds a repository root with a deployments directory.
type repo struct {
	root string
	dep  string
	out  string
}

func newRepo(t *testing.T) repo {
	t.Helper()
	root := t.TempDir()
	return repo{root: root, dep: filepath.Join(root, "deployments"), out: t.TempDir()}
}

func (r repo) options() Options {
	return Options{RepoRoot: r.root, DeploymentsDir: r.dep, OutputDir: r.out, Revision: testRevision}
}

// addApp writes deployments/<group>/<name>/config.yaml.
func (r repo) addApp(t *testing.T, grp, name, config string) {
	t.Helper()
	write(t, filepath.Join(r.dep, grp, name, "config.yaml"), config)
}

func (r repo) run(g meta.Group) error {
	return Group(r.options(), g, map[string]string{})
}

func (r repo) appSet(t *testing.T, name string) string {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(r.out, "appsets", name+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(got)
}

func appConfig(name, source string) string {
	return "name: " + name + "\nchart:\n  source: " + source + "\n"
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

func TestGroup_WritesOnlyAppSet(t *testing.T) {
	r := newRepo(t)
	r.addApp(t, "mgmt", "app-a", appConfig("app-a", "../../../charts/app-a"))

	if err := r.run(group); err != nil {
		t.Fatal(err)
	}
	got := r.appSet(t, "mgmt-app-a")
	for _, want := range []string{"kind: ApplicationSet", "name: mgmt-app-a"} {
		if !strings.Contains(got, want) {
			t.Errorf("appset missing %q: %s", want, got)
		}
	}
	entries, err := os.ReadDir(r.out)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "appsets" {
		t.Errorf("output entries = %v, want only appsets", entries)
	}
	files, err := os.ReadDir(filepath.Join(r.out, "appsets"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name() != "mgmt-app-a.yaml" {
		t.Errorf("appsets entries = %v, want only mgmt-app-a.yaml", files)
	}
	if exists(filepath.Join(r.out, "groups")) {
		t.Error("groups directory should not exist")
	}
}

func TestGroup_NoGroupDirectory(t *testing.T) {
	r := newRepo(t)

	if err := r.run(group); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(r.out, "appsets")) {
		t.Error("appsets directory should not exist")
	}
}

func TestGroup_IgnoresPlainFiles(t *testing.T) {
	r := newRepo(t)
	write(t, filepath.Join(r.dep, "mgmt", "README.md"), "notes\n")

	if err := r.run(group); err != nil {
		t.Fatalf("err = %v, want none", err)
	}
}

func TestGroup_DirectoryWithoutConfig(t *testing.T) {
	r := newRepo(t)
	write(t, filepath.Join(r.dep, "mgmt", "charts", "old.yaml"), "x: y\n")

	err := r.run(group)
	if err == nil || !strings.Contains(err.Error(), "charts") {
		t.Errorf("err = %v, want error naming charts", err)
	}
}

func TestGroup_LocalChartPath(t *testing.T) {
	r := newRepo(t)
	r.addApp(t, "mgmt", "app-a", appConfig("app-a", "../../../charts/podinfo"))

	if err := r.run(group); err != nil {
		t.Fatal(err)
	}
	got := r.appSet(t, "mgmt-app-a")
	for _, want := range []string{"path: charts/podinfo", "targetRevision: " + testRevision} {
		if !strings.Contains(got, want) {
			t.Errorf("appset missing %q: %s", want, got)
		}
	}
}

func TestGroup_LocalChartOutsideRepo(t *testing.T) {
	r := newRepo(t)
	r.addApp(t, "mgmt", "app-a", appConfig("app-a", "../../../../outside"))

	err := r.run(group)
	if err == nil || !strings.Contains(err.Error(), "app-a") {
		t.Errorf("err = %v, want error naming app-a", err)
	}
	if exists(filepath.Join(r.out, "appsets")) {
		t.Error("appset was written for a chart outside the repository")
	}
}

func TestGroup_ValuesFile(t *testing.T) {
	r := newRepo(t)
	r.addApp(t, "mgmt", "app-a", appConfig("app-a", "../../../charts/app-a"))
	r.addApp(t, "mgmt", "app-b", appConfig("app-b", "../../../charts/app-b"))
	write(t, filepath.Join(r.dep, "mgmt", "app-a", "values.yaml"), "a: 1\n")

	if err := r.run(group); err != nil {
		t.Fatal(err)
	}
	with := r.appSet(t, "mgmt-app-a")
	if !strings.Contains(with, "$values/deployments/mgmt/app-a/values.yaml") || !strings.Contains(with, "ref: values") {
		t.Errorf("appset lacks the values file: %s", with)
	}
	without := r.appSet(t, "mgmt-app-b")
	if strings.Contains(without, "ref: values") || strings.Contains(without, "valueFiles") {
		t.Errorf("appset has a values source without values.yaml: %s", without)
	}
}

func TestGroup_OCISource(t *testing.T) {
	r := newRepo(t)
	r.addApp(t, "mgmt", "app-a",
		"name: app-a\nchart:\n  source: oci://public.ecr.aws/aws-controllers-k8s/\n  name: iam-chart\n  version: 1.13.0\n")

	if err := r.run(group); err != nil {
		t.Fatal(err)
	}
	got := r.appSet(t, "mgmt-app-a")
	for _, want := range []string{"repoURL: public.ecr.aws/aws-controllers-k8s\n", "chart: iam-chart", "targetRevision: 1.13.0"} {
		if !strings.Contains(got, want) {
			t.Errorf("appset missing %q: %s", want, got)
		}
	}
}

func TestGroup_HTTPSource(t *testing.T) {
	r := newRepo(t)
	r.addApp(t, "mgmt", "app-a",
		"name: app-a\nchart:\n  source: https://charts.jetstack.io\n  name: cert-manager\n  version: 1.0.0\n")

	if err := r.run(group); err != nil {
		t.Fatal(err)
	}
	got := r.appSet(t, "mgmt-app-a")
	for _, want := range []string{"repoURL: https://charts.jetstack.io\n", "chart: cert-manager"} {
		if !strings.Contains(got, want) {
			t.Errorf("appset missing %q: %s", want, got)
		}
	}
}

func TestGroup_SharedNamespace(t *testing.T) {
	r := newRepo(t)
	for _, app := range []string{"app-a", "app-b"} {
		r.addApp(t, "mgmt", app, "name: "+app+"\nnamespace: shared\nchart:\n  source: ../../../charts/"+app+"\n")
	}
	if err := r.run(group); err != nil {
		t.Fatal(err)
	}
	got := r.appSet(t, "mgmt-app-a")
	if !strings.Contains(got, "namespace: shared") {
		t.Errorf("appset missing namespace: shared: %s", got)
	}
}

func TestGroup_PruneFalse(t *testing.T) {
	r := newRepo(t)
	r.addApp(t, "mgmt", "app-a", appConfig("app-a", "../../../charts/a")+"syncOptions:\n  prune: false\n")
	if err := r.run(group); err != nil {
		t.Fatal(err)
	}
	if got := r.appSet(t, "mgmt-app-a"); !strings.Contains(got, "prune: false") {
		t.Errorf("appset does not disable prune: %s", got)
	}
}

func TestGroup_RespectIgnoreDifferences(t *testing.T) {
	cases := map[string]bool{
		"": false,
		"syncOptions:\n  respectIgnoreDifferences: true\n": true,
	}
	for extra, want := range cases {
		r := newRepo(t)
		r.addApp(t, "mgmt", "app-a", appConfig("app-a", "../../../charts/a")+extra)
		if err := r.run(group); err != nil {
			t.Fatal(err)
		}
		got := r.appSet(t, "mgmt-app-a")
		if strings.Contains(got, "RespectIgnoreDifferences=true") != want {
			t.Errorf("config %q: want RespectIgnoreDifferences=%v in appset: %s", extra, want, got)
		}
	}
}

func TestGroup_DuplicateAppSetName(t *testing.T) {
	r := newRepo(t)
	r.addApp(t, "a-b", "c", appConfig("c", "../../../charts/c"))
	r.addApp(t, "a", "b-c", appConfig("b-c", "../../../charts/c"))
	seen := map[string]string{}
	sel := group.ClusterSelector
	if err := Group(r.options(), meta.Group{Name: "a-b", ClusterSelector: sel}, seen); err != nil {
		t.Fatal(err)
	}
	err := Group(r.options(), meta.Group{Name: "a", ClusterSelector: sel}, seen)
	if err == nil {
		t.Fatal("expected an error for the duplicate ApplicationSet name")
	}
	for _, want := range []string{"a-b-c", "a-b/c", "a/b-c"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want it to name %q", err, want)
		}
	}
}
