package renderer

import (
	"testing"

	"github.com/fergalhk-lab/core-infrastructure/util/render-chart/config"
	"github.com/stretchr/testify/assert"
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
			assert.Equal(t, tt.want, helmArgs(cfg))
		})
	}
}
