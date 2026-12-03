package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fergalhk-lab/core-infrastructure/util/render-chart/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeConfig(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func TestParseConfig_Valid(t *testing.T) {
	path := writeConfig(t, "my-release.yaml", `
name: my-release
chart:
  source: https://charts.example.com
  version: 1.2.3
  name: example-chart
values:
  replicaCount: 2
  image:
    tag: latest
`)
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	assert.Equal(t, "my-release", cfg.Name)
	assert.Equal(t, "my-release", cfg.GetNamespace())
	assert.Equal(t, "https://charts.example.com", cfg.Chart.Source)
	assert.Equal(t, "1.2.3", cfg.Chart.Version)
	assert.Equal(t, "example-chart", cfg.Chart.Name)
	assert.False(t, cfg.Chart.IsOCI())
	assert.Equal(t, map[string]any{"replicaCount": float64(2), "image": map[string]any{"tag": "latest"}}, cfg.Values)
}

func TestParseConfig_CustomNamespace(t *testing.T) {
	path := writeConfig(t, "my-release.yaml", `
name: my-release
namespace: custom-namespace
chart:
  source: https://charts.example.com
  version: 1.2.3
  name: example-chart
values:
  replicaCount: 2
  image:
    tag: latest
`)
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	assert.Equal(t, "my-release", cfg.Name)
	assert.Equal(t, "custom-namespace", cfg.GetNamespace())
}

func TestParseConfig_ChartNameFallback(t *testing.T) {
	path := writeConfig(t, "my-release.yaml", `
name: my-release
chart:
  source: https://charts.example.com
  version: 1.2.3
`)
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	assert.Equal(t, "my-release", cfg.ChartName())
	assert.Empty(t, cfg.Chart.Name)
}

func TestParseConfig_NoValues(t *testing.T) {
	path := writeConfig(t, "my-release.yaml", `
name: my-release
chart:
  source: https://charts.example.com
  version: 1.2.3
  name: example-chart
`)
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	assert.Nil(t, cfg.Values)
}

func TestParseConfig_FilenameMismatch(t *testing.T) {
	path := writeConfig(t, "wrong-name.yaml", `
name: my-release
chart:
  source: https://charts.example.com
  version: 1.2.3
  name: example-chart
`)
	_, err := config.ParseConfig(path)
	require.Error(t, err)
	assert.ErrorIs(t, err, config.ErrFilenameMismatch)
}

func TestParseConfig_MissingFile(t *testing.T) {
	_, err := config.ParseConfig("/nonexistent/path/foo.yaml")
	require.Error(t, err)
}

func TestParseConfig_MissingRequiredFields(t *testing.T) {
	path := writeConfig(t, "my-release.yaml", `
name: my-release
chart:
  source: https://charts.example.com
`)
	_, err := config.ParseConfig(path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing required fields")
}

func TestParseConfig_ExtraObjects(t *testing.T) {
	path := writeConfig(t, "my-release.yaml", `
name: my-release
chart:
  source: https://charts.example.com
  version: 1.2.3
  name: example-chart
extraObjects:
  - apiVersion: v1
    kind: ConfigMap
    metadata:
      name: my-config
    data:
      key: value
`)
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	require.Len(t, cfg.ExtraObjects, 1)
	assert.Equal(t, "v1", cfg.ExtraObjects[0]["apiVersion"])
	assert.Equal(t, "ConfigMap", cfg.ExtraObjects[0]["kind"])
}

func TestParseConfig_NoExtraObjects(t *testing.T) {
	path := writeConfig(t, "my-release.yaml", `
name: my-release
chart:
  source: https://charts.example.com
  version: 1.2.3
  name: example-chart
`)
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	assert.Nil(t, cfg.ExtraObjects)
}

func TestParseConfig_LocalChart(t *testing.T) {
	path := writeConfig(t, "my-release.yaml", `
name: my-release
chart:
  source: ../../charts/my-chart
values:
  key: value
`)
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	assert.True(t, cfg.Chart.IsLocal())
	assert.False(t, cfg.Chart.IsOCI())
	assert.Equal(t, "../../charts/my-chart", cfg.Chart.Source)
	assert.Empty(t, cfg.Chart.Version)
	assert.Equal(t, filepath.Dir(path), cfg.ConfigDir)
}

func TestParseConfig_LocalChartMissingSource(t *testing.T) {
	path := writeConfig(t, "my-release.yaml", `
name: my-release
chart:
  version: 1.2.3
`)
	_, err := config.ParseConfig(path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing required fields")
}

func TestParseConfig_ConfigDir(t *testing.T) {
	path := writeConfig(t, "my-release.yaml", `
name: my-release
chart:
  source: https://charts.example.com
  version: 1.2.3
`)
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	assert.Equal(t, filepath.Dir(path), cfg.ConfigDir)
}

func TestParseConfig_InvalidNamespace(t *testing.T) {
	for _, ns := range []string{"a/b", "..", "Upper", "-x", "x-", strings.Repeat("a", 64)} {
		path := writeConfig(t, "my-release.yaml", "name: my-release\nnamespace: \""+ns+"\"\nchart:\n  source: ./local\n")
		_, err := config.ParseConfig(path)
		require.ErrorIs(t, err, config.ErrInvalidNamespace, ns)
	}
}

func TestGetPrune(t *testing.T) {
	base := "name: my-release\nchart:\n  source: ./local\n"
	cases := map[string]bool{
		"":                               true,
		"syncOptions: {}\n":              true,
		"syncOptions:\n  prune: true\n":  true,
		"syncOptions:\n  prune: false\n": false,
	}
	for extra, want := range cases {
		cfg, err := config.ParseConfig(writeConfig(t, "my-release.yaml", base+extra))
		require.NoError(t, err)
		assert.Equal(t, want, cfg.GetPrune(), "config: %q", extra)
	}
}

func TestGetRespectIgnoreDifferences(t *testing.T) {
	base := "name: my-release\nchart:\n  source: ./local\n"
	cases := map[string]bool{
		"":                  false,
		"syncOptions: {}\n": false,
		"syncOptions:\n  respectIgnoreDifferences: true\n":  true,
		"syncOptions:\n  respectIgnoreDifferences: false\n": false,
	}
	for extra, want := range cases {
		cfg, err := config.ParseConfig(writeConfig(t, "my-release.yaml", base+extra))
		require.NoError(t, err)
		assert.Equal(t, want, cfg.GetRespectIgnoreDifferences(), "config: %q", extra)
	}
}

func TestParseConfig_OCIChart(t *testing.T) {
	path := writeConfig(t, "my-release.yaml", `
name: my-release
chart:
  source: oci://registry.example.com/charts
  name: example-chart
  version: 1.2.3
`)
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	assert.True(t, cfg.Chart.IsOCI())
	assert.False(t, cfg.Chart.IsLocal())
}

func TestParseConfig_OCIChartMissingVersion(t *testing.T) {
	path := writeConfig(t, "my-release.yaml", `
name: my-release
chart:
  source: oci://registry.example.com/charts
`)
	_, err := config.ParseConfig(path)
	require.ErrorContains(t, err, "chart.version")
}
