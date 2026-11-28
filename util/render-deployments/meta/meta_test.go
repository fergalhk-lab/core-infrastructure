package meta_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/meta"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse_Valid(t *testing.T) {
	m, err := meta.Parse([]byte(`
groups:
  - name: management
    clusterSelector:
      matchLabels:
        cluster-type: management
`))
	require.NoError(t, err)
	require.Len(t, m.Groups, 1)
	assert.Equal(t, "management", m.Groups[0].Name)
	assert.Equal(t, map[string]any{"matchLabels": map[string]any{"cluster-type": "management"}}, m.Groups[0].ClusterSelector)
}

func TestParse_MatchExpressionsOnly(t *testing.T) {
	_, err := meta.Parse([]byte(`
groups:
  - name: management
    clusterSelector:
      matchExpressions:
        - key: cluster-type
          operator: In
          values: [management]
`))
	require.NoError(t, err)
}

func TestParse_NoGroups(t *testing.T) {
	_, err := meta.Parse([]byte(`groups: []`))
	require.Error(t, err)
}

func TestParse_InvalidName(t *testing.T) {
	for _, name := range []string{"", "Management", "a_b", "-a"} {
		t.Run(name, func(t *testing.T) {
			_, err := meta.Parse([]byte(`
groups:
  - name: "` + name + `"
    clusterSelector:
      matchLabels:
        a: b
`))
			require.Error(t, err)
		})
	}
}

func TestParse_DuplicateName(t *testing.T) {
	_, err := meta.Parse([]byte(`
groups:
  - name: management
    clusterSelector:
      matchLabels: {a: b}
  - name: management
    clusterSelector:
      matchLabels: {a: b}
`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "management")
}

func TestParse_MissingSelector(t *testing.T) {
	_, err := meta.Parse([]byte(`
groups:
  - name: management
`))
	require.Error(t, err)
}

func TestParse_EmptyMatchLabels(t *testing.T) {
	_, err := meta.Parse([]byte(`
groups:
  - name: management
    clusterSelector:
      matchLabels: {}
`))
	require.Error(t, err)
}

func TestParse_UnknownSelectorKey(t *testing.T) {
	_, err := meta.Parse([]byte(`
groups:
  - name: management
    clusterSelector:
      labels: {a: b}
`))
	require.Error(t, err)
}

func TestParse_UnknownField(t *testing.T) {
	cases := map[string]string{
		"group level": `
groups:
  - name: management
    clusterSelector:
      matchLabels: {a: b}
    extra: value
`,
		"top level": `
groups:
  - name: management
    clusterSelector:
      matchLabels: {a: b}
extra: value
`,
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := meta.Parse([]byte(input))
			require.Error(t, err)
		})
	}
}

func TestParse_NameLength(t *testing.T) {
	doc := func(name string) []byte {
		return []byte("groups:\n  - name: " + name + "\n    clusterSelector:\n      matchLabels: {a: b}\n")
	}
	_, err := meta.Parse(doc(strings.Repeat("a", 63)))
	require.NoError(t, err)
	_, err = meta.Parse(doc(strings.Repeat("a", 64)))
	require.Error(t, err)
}

func TestParse_MatchLabelsNotMap(t *testing.T) {
	_, err := meta.Parse([]byte(`
groups:
  - name: management
    clusterSelector: {matchLabels: foo}
`))
	require.Error(t, err)
}

func TestParse_MatchExpressionsNotList(t *testing.T) {
	_, err := meta.Parse([]byte(`
groups:
  - name: management
    clusterSelector: {matchExpressions: foo}
`))
	require.Error(t, err)
}

func TestParse_EmptySelector(t *testing.T) {
	_, err := meta.Parse([]byte(`
groups:
  - name: management
    clusterSelector: {}
`))
	require.Error(t, err)
}

func mkdirs(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		require.NoError(t, os.Mkdir(filepath.Join(dir, n), 0o755))
	}
	return dir
}

func managementMeta() *meta.Meta {
	return &meta.Meta{Groups: []meta.Group{{Name: "management"}}}
}

func TestCheckDirs_UnlistedDirectory(t *testing.T) {
	dir := mkdirs(t, "management", "other")
	err := managementMeta().CheckDirs(dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "other")
}

func TestCheckDirs_IgnoresFiles(t *testing.T) {
	dir := mkdirs(t, "management")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "meta.yaml"), nil, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "README.md"), nil, 0o644))
	require.NoError(t, managementMeta().CheckDirs(dir))
}

func TestLoad_MissingFile(t *testing.T) {
	_, err := meta.Load(t.TempDir())
	require.Error(t, err)
}

const validMeta = `
groups:
  - name: management
    clusterSelector:
      matchLabels: {a: b}
`

func TestLoad_Valid(t *testing.T) {
	dir := mkdirs(t, "management")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "meta.yaml"), []byte(validMeta), 0o644))
	m, err := meta.Load(dir)
	require.NoError(t, err)
	require.Len(t, m.Groups, 1)
}

func TestLoad_UnlistedDirectory(t *testing.T) {
	dir := mkdirs(t, "management", "other")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "meta.yaml"), []byte(validMeta), 0o644))
	_, err := meta.Load(dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "other")
}
