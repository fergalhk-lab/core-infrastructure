package appset_test

import (
	"testing"

	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/appset"
	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/meta"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func edgeGroup() meta.Group {
	return meta.Group{
		Name:            "edge",
		ClusterSelector: map[string]any{"matchLabels": map[string]any{"cluster-type": "edge"}},
	}
}

// render marshals the app and decodes the YAML back into a plain map.
func render(t *testing.T, g meta.Group, a appset.App) map[string]any {
	t.Helper()
	out, err := appset.Marshal(g, a, "abc123")
	require.NoError(t, err)
	var doc map[string]any
	require.NoError(t, yaml.Unmarshal(out, &doc))
	return doc
}

var app = appset.App{Name: "podinfo", Namespace: "web", Prune: true}

func TestBuild_Metadata(t *testing.T) {
	doc := render(t, edgeGroup(), app)
	assert.Equal(t, "argoproj.io/v1alpha1", doc["apiVersion"])
	assert.Equal(t, "ApplicationSet", doc["kind"])
	md := doc["metadata"].(map[string]any)
	assert.Equal(t, "edge-podinfo", md["name"])
	assert.Equal(t, "argocd", md["namespace"])
	assert.Equal(t, "edge-podinfo", appset.Name(edgeGroup(), "podinfo"))
}

func TestBuild_ClustersGeneratorOnly(t *testing.T) {
	selectors := []map[string]any{
		edgeGroup().ClusterSelector,
		{"matchExpressions": []any{
			map[string]any{"key": "cluster-type", "operator": "In", "values": []any{"edge"}},
		}},
	}
	for _, sel := range selectors {
		g := meta.Group{Name: "edge", ClusterSelector: sel}
		gens := render(t, g, app)["spec"].(map[string]any)["generators"].([]any)
		require.Len(t, gens, 1)
		assert.Equal(t, map[string]any{"clusters": map[string]any{"selector": sel}}, gens[0])
	}
}

func TestBuild_Template(t *testing.T) {
	doc := render(t, edgeGroup(), app)
	tpl := doc["spec"].(map[string]any)["template"].(map[string]any)
	assert.Equal(t, "edge-{{.name}}-podinfo", tpl["metadata"].(map[string]any)["name"])
	spec := tpl["spec"].(map[string]any)
	assert.Equal(t, "default", spec["project"])
	assert.Equal(t, map[string]any{"server": "{{.server}}", "namespace": "web"}, spec["destination"])
}

func TestBuild_Policies(t *testing.T) {
	doc := render(t, edgeGroup(), app)
	spec := doc["spec"].(map[string]any)
	assert.Equal(t, true, spec["goTemplate"])
	assert.Equal(t, []any{"missingkey=error"}, spec["goTemplateOptions"])
	assert.Equal(t, map[string]any{"preserveResourcesOnDeletion": true}, spec["syncPolicy"])

	sp := spec["template"].(map[string]any)["spec"].(map[string]any)["syncPolicy"].(map[string]any)
	assert.Equal(t, map[string]any{"prune": true, "selfHeal": true}, sp["automated"])
	assert.Equal(t, []any{"ServerSideApply=true"}, sp["syncOptions"])
	assert.Equal(t, map[string]any{
		"limit":   float64(5),
		"backoff": map[string]any{"duration": "30s", "factor": float64(2), "maxDuration": "5m"},
	}, sp["retry"])
}

func TestBuild_PruneFalse(t *testing.T) {
	a := app
	a.Prune = false
	doc := render(t, edgeGroup(), a)
	sp := doc["spec"].(map[string]any)["template"].(map[string]any)["spec"].(map[string]any)["syncPolicy"].(map[string]any)
	assert.Equal(t, map[string]any{"prune": false, "selfHeal": true}, sp["automated"])
}

func TestBuild_RespectIgnoreDifferences(t *testing.T) {
	a := app
	a.RespectIgnoreDifferences = true
	doc := render(t, edgeGroup(), a)
	sp := doc["spec"].(map[string]any)["template"].(map[string]any)["spec"].(map[string]any)["syncPolicy"].(map[string]any)
	assert.Equal(t, []any{"ServerSideApply=true", "RespectIgnoreDifferences=true"}, sp["syncOptions"])
}

func templateSpec(doc map[string]any) map[string]any {
	return doc["spec"].(map[string]any)["template"].(map[string]any)["spec"].(map[string]any)
}

func TestBuild_RemoteChartWithValues(t *testing.T) {
	a := app
	a.Chart = appset.Chart{RepoURL: "https://stefanprodan.github.io/podinfo", Name: "podinfo", Version: "6.17.0"}
	a.ValuesFile = "deployments/edge/podinfo/values.yaml"
	sources := templateSpec(render(t, edgeGroup(), a))["sources"]
	assert.Equal(t, []any{
		map[string]any{
			"repoURL":        "https://stefanprodan.github.io/podinfo",
			"chart":          "podinfo",
			"targetRevision": "6.17.0",
			"helm": map[string]any{
				"releaseName": "podinfo",
				"valueFiles":  []any{"$values/deployments/edge/podinfo/values.yaml"},
			},
		},
		map[string]any{
			"repoURL":        appset.CoreRepoURL,
			"targetRevision": "abc123",
			"ref":            "values",
		},
	}, sources)
}

func TestBuild_LocalChartWithoutValues(t *testing.T) {
	a := app
	a.Chart = appset.Chart{Path: "charts/podinfo"}
	sources := templateSpec(render(t, edgeGroup(), a))["sources"]
	assert.Equal(t, []any{
		map[string]any{
			"repoURL":        appset.CoreRepoURL,
			"path":           "charts/podinfo",
			"targetRevision": "abc123",
			"helm":           map[string]any{"releaseName": "podinfo"},
		},
	}, sources)
}

func TestBuild_NoSingleSource(t *testing.T) {
	assert.NotContains(t, templateSpec(render(t, edgeGroup(), app)), "source")
}
