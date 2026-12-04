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

// writeConfig writes content to {tmp}/{app}/config.yaml and returns that path.
func writeConfig(t *testing.T, app, content string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), app)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func TestParseConfig_Valid(t *testing.T) {
	path := writeConfig(t, "my-release", `
name: my-release
chart:
  source: https://charts.example.com
  version: 1.2.3
  name: example-chart
`)
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	assert.Equal(t, "my-release", cfg.Name)
	assert.Equal(t, "my-release", cfg.GetNamespace())
	assert.Equal(t, "https://charts.example.com", cfg.Chart.Source)
	assert.Equal(t, "1.2.3", cfg.Chart.Version)
	assert.Equal(t, "example-chart", cfg.Chart.Name)
	assert.False(t, cfg.Chart.IsOCI())
}

func TestParseConfig_CustomNamespace(t *testing.T) {
	path := writeConfig(t, "my-release", `
name: my-release
namespace: custom-namespace
chart:
  source: https://charts.example.com
  version: 1.2.3
  name: example-chart
`)
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	assert.Equal(t, "my-release", cfg.Name)
	assert.Equal(t, "custom-namespace", cfg.GetNamespace())
}

func TestParseConfig_ChartNameFallback(t *testing.T) {
	path := writeConfig(t, "my-release", `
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

func TestParseConfig_ValuesFile(t *testing.T) {
	path := writeConfig(t, "podinfo", "name: podinfo\nchart:\n  source: ./local\n")
	dir := filepath.Dir(path)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "values.yaml"), []byte("a: 1\n"), 0o644))
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "values.yaml"), cfg.ValuesPath)
}

func TestParseConfig_NoValuesFile(t *testing.T) {
	path := writeConfig(t, "podinfo", "name: podinfo\nchart:\n  source: ./local\n")
	cfg, err := config.ParseConfig(path)
	require.NoError(t, err)
	assert.Equal(t, "", cfg.ValuesPath)
}

func TestParseConfig_RejectsUnknownFields(t *testing.T) {
	cases := map[string]string{
		"values":       "values:\n  a: 1\n",
		"extraObjects": "extraObjects: []\n",
	}
	for key, extra := range cases {
		path := writeConfig(t, "my-release", "name: my-release\nchart:\n  source: ./local\n"+extra)
		_, err := config.ParseConfig(path)
		require.Error(t, err, key)
		assert.Contains(t, err.Error(), key)
	}
}

func TestParseConfig_NameMismatch(t *testing.T) {
	path := writeConfig(t, "wrong-name", `
name: my-release
chart:
  source: https://charts.example.com
  version: 1.2.3
  name: example-chart
`)
	_, err := config.ParseConfig(path)
	require.Error(t, err)
	assert.ErrorIs(t, err, config.ErrNameMismatch)
}

func TestParseConfig_MissingFile(t *testing.T) {
	_, err := config.ParseConfig("/nonexistent/path/config.yaml")
	require.Error(t, err)
}

func TestParseConfig_MissingRequiredFields(t *testing.T) {
	path := writeConfig(t, "my-release", `
name: my-release
chart:
  source: https://charts.example.com
`)
	_, err := config.ParseConfig(path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing required fields")
}

func TestParseConfig_LocalChart(t *testing.T) {
	path := writeConfig(t, "my-release", `
name: my-release
chart:
  source: ../../charts/my-chart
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
	path := writeConfig(t, "my-release", `
name: my-release
chart:
  version: 1.2.3
`)
	_, err := config.ParseConfig(path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing required fields")
}

func TestParseConfig_ConfigDir(t *testing.T) {
	path := writeConfig(t, "my-release", `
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
		path := writeConfig(t, "my-release", "name: my-release\nnamespace: \""+ns+"\"\nchart:\n  source: ./local\n")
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
		cfg, err := config.ParseConfig(writeConfig(t, "my-release", base+extra))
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
		cfg, err := config.ParseConfig(writeConfig(t, "my-release", base+extra))
		require.NoError(t, err)
		assert.Equal(t, want, cfg.GetRespectIgnoreDifferences(), "config: %q", extra)
	}
}

func TestParseConfig_OCIChart(t *testing.T) {
	path := writeConfig(t, "my-release", `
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
	path := writeConfig(t, "my-release", `
name: my-release
chart:
  source: oci://registry.example.com/charts
`)
	_, err := config.ParseConfig(path)
	require.ErrorContains(t, err, "chart.version")
}
