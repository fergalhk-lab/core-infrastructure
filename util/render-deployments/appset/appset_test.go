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

// render marshals the group and decodes the YAML back into a plain map.
func render(t *testing.T, g meta.Group) map[string]any {
	t.Helper()
	out, err := appset.Marshal(g)
	require.NoError(t, err)
	var doc map[string]any
	require.NoError(t, yaml.Unmarshal(out, &doc))
	return doc
}

func matrixGenerators(t *testing.T, doc map[string]any) []any {
	t.Helper()
	gens := doc["spec"].(map[string]any)["generators"].([]any)
	require.Len(t, gens, 1)
	return gens[0].(map[string]any)["matrix"].(map[string]any)["generators"].([]any)
}

func TestBuild_Metadata(t *testing.T) {
	doc := render(t, edgeGroup())
	assert.Equal(t, "argoproj.io/v1alpha1", doc["apiVersion"])
	assert.Equal(t, "ApplicationSet", doc["kind"])
	md := doc["metadata"].(map[string]any)
	assert.Equal(t, "edge", md["name"])
	assert.Equal(t, "argocd", md["namespace"])
}

func TestBuild_SelectorPassedThrough(t *testing.T) {
	selectors := []map[string]any{
		edgeGroup().ClusterSelector,
		{"matchExpressions": []any{
			map[string]any{"key": "cluster-type", "operator": "In", "values": []any{"edge"}},
		}},
	}
	for _, sel := range selectors {
		g := meta.Group{Name: "edge", ClusterSelector: sel}
		gens := matrixGenerators(t, render(t, g))
		clusters := gens[0].(map[string]any)["clusters"].(map[string]any)
		assert.Equal(t, sel, clusters["selector"])
	}
}

func TestBuild_GitDirectory(t *testing.T) {
	gens := matrixGenerators(t, render(t, edgeGroup()))
	git := gens[1].(map[string]any)["git"].(map[string]any)
	assert.Equal(t, appset.RepoURL, git["repoURL"])
	assert.Equal(t, "HEAD", git["revision"])
	assert.Equal(t, []any{map[string]any{"path": "groups/edge/*/*"}}, git["directories"])
}

func TestBuild_Template(t *testing.T) {
	doc := render(t, edgeGroup())
	tpl := doc["spec"].(map[string]any)["template"].(map[string]any)
	assert.Equal(t, "edge-{{.name}}-{{.path.basename}}", tpl["metadata"].(map[string]any)["name"])
	spec := tpl["spec"].(map[string]any)
	assert.Equal(t, "default", spec["project"])
	src := spec["source"].(map[string]any)
	assert.Equal(t, appset.RepoURL, src["repoURL"])
	assert.Equal(t, "HEAD", src["targetRevision"])
	assert.Equal(t, "{{.path.path}}", src["path"])
	dst := spec["destination"].(map[string]any)
	assert.Equal(t, "{{.server}}", dst["server"])
	assert.Equal(t, "{{index .path.segments 2}}", dst["namespace"])
}

func TestBuild_Policies(t *testing.T) {
	doc := render(t, edgeGroup())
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
