package renderer

import (
	"path/filepath"
	"testing"

	"github.com/fergalhk-lab/core-infrastructure/util/render-chart/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHelmArgs(t *testing.T) {
	tail := []string{"--namespace", "my-release", "--include-crds", "--values", "/x/values.yaml"}
	withTail := func(head ...string) []string {
		return append(head, tail...)
	}
	ociArgs := withTail("template", "my-release", "oci://registry.example.com/charts/example-chart", "--version", "1.2.3")

	tests := []struct {
		name       string
		namespace  string
		valuesPath string
		chart      config.ChartConfig
		want       []string
	}{
		{
			name:       "repository",
			valuesPath: "/x/values.yaml",
			chart:      config.ChartConfig{Source: "https://charts.example.com", Name: "example-chart", Version: "1.2.3"},
			want:       withTail("template", "my-release", "example-chart", "--repo", "https://charts.example.com", "--version", "1.2.3"),
		},
		{
			name:       "oci",
			valuesPath: "/x/values.yaml",
			chart:      config.ChartConfig{Source: "oci://registry.example.com/charts", Name: "example-chart", Version: "1.2.3"},
			want:       ociArgs,
		},
		{
			name:       "oci trailing slash",
			valuesPath: "/x/values.yaml",
			chart:      config.ChartConfig{Source: "oci://registry.example.com/charts/", Name: "example-chart", Version: "1.2.3"},
			want:       ociArgs,
		},
		{
			name:       "oci no chart name",
			valuesPath: "/x/values.yaml",
			chart:      config.ChartConfig{Source: "oci://registry.example.com/charts", Version: "1.2.3"},
			want:       withTail("template", "my-release", "oci://registry.example.com/charts/my-release", "--version", "1.2.3"),
		},
		{
			name:       "local",
			valuesPath: "/x/values.yaml",
			chart:      config.ChartConfig{Source: "../../charts/my-chart"},
			want:       withTail("template", "my-release", "../../charts/my-chart"),
		},
		{
			name:       "namespace override",
			valuesPath: "/x/values.yaml",
			namespace:  "other",
			chart:      config.ChartConfig{Source: "../../charts/my-chart"},
			want: []string{"template", "my-release", "../../charts/my-chart",
				"--namespace", "other", "--include-crds", "--values", "/x/values.yaml"},
		},
		{
			name:  "no values file",
			chart: config.ChartConfig{Source: "../../charts/my-chart"},
			want:  []string{"template", "my-release", "../../charts/my-chart", "--namespace", "my-release", "--include-crds"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{Name: "my-release", Namespace: tt.namespace, Chart: tt.chart, ValuesPath: tt.valuesPath}
			got, err := helmArgs(cfg)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestHelmArgsMakesValuesPathAbsolute(t *testing.T) {
	cfg := &config.Config{
		Name:       "my-release",
		Chart:      config.ChartConfig{Source: "../../charts/my-chart"},
		ConfigDir:  "deployments/g/app",
		ValuesPath: "deployments/g/app/values.yaml",
	}
	got, err := helmArgs(cfg)
	require.NoError(t, err)
	require.Equal(t, "--values", got[len(got)-2])
	assert.True(t, filepath.IsAbs(got[len(got)-1]), "got %q", got[len(got)-1])
}

func TestDependencyRepositories(t *testing.T) {
	tests := []struct {
		name      string
		chartYAML string
		want      []string
	}{
		{
			name: "https and http kept, file and oci skipped",
			chartYAML: `apiVersion: v2
name: wrapper
version: 0.1.0
dependencies:
  - name: a
    repository: https://charts.example.com
    version: 1.0.0
  - name: b
    repository: file://../application
    version: 0.1.0
  - name: c
    repository: oci://registry.example.com/charts
    version: 1.0.0
  - name: d
    repository: http://charts.example.org
    version: 1.0.0
`,
			want: []string{"https://charts.example.com", "http://charts.example.org"},
		},
		{
			name: "same repository once",
			chartYAML: `dependencies:
  - name: a
    repository: https://charts.example.com
  - name: b
    repository: https://charts.example.com
`,
			want: []string{"https://charts.example.com"},
		},
		{
			name:      "no dependencies",
			chartYAML: "apiVersion: v2\nname: plain\nversion: 0.1.0\n",
			want:      nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dependencyRepositories([]byte(tt.chartYAML))
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDependencyRepositoriesInvalidYAML(t *testing.T) {
	_, err := dependencyRepositories([]byte("dependencies: ["))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse Chart.yaml")
}
