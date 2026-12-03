// Package appset builds the ArgoCD ApplicationSet for one app of a deployment group.
package appset

import (
	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/meta"
	"sigs.k8s.io/yaml"
)

// RepoURL is the Git repository that holds the deployments.
const RepoURL = "https://github.com/fergalhk-lab/k8s-deployments"

// App holds the values of one app that the ApplicationSet needs.
type App struct {
	Name      string // chart config file name without .yaml
	Namespace string
	Prune     bool
	// RespectIgnoreDifferences adds the sync option RespectIgnoreDifferences=true.
	RespectIgnoreDifferences bool
}

// Name returns the ApplicationSet name: g.Name + "-" + app.
func Name(g meta.Group, app string) string {
	return g.Name + "-" + app
}

// Build returns the ApplicationSet for app a of group g as a plain data structure.
// The ApplicationSet creates one Application for each cluster that g selects.
// The {{ }} strings are ArgoCD templates. They are kept as literal text.
func Build(g meta.Group, a App) map[string]any {
	syncOptions := []any{"ServerSideApply=true"}
	// RespectIgnoreDifferences makes a sync keep the live value of each field that an ignoreDifferences rule names.
	// For an array path, the sync keeps the complete live array. For this reason it is off by default.
	if a.RespectIgnoreDifferences {
		syncOptions = append(syncOptions, "RespectIgnoreDifferences=true")
	}
	return map[string]any{
		"apiVersion": "argoproj.io/v1alpha1",
		"kind":       "ApplicationSet",
		"metadata": map[string]any{
			"name":      Name(g, a.Name),
			"namespace": "argocd",
		},
		"spec": map[string]any{
			"goTemplate":        true,
			"goTemplateOptions": []any{"missingkey=error"},
			"syncPolicy": map[string]any{
				"preserveResourcesOnDeletion": true,
			},
			"generators": []any{
				map[string]any{
					"clusters": map[string]any{
						"selector": g.ClusterSelector,
					},
				},
			},
			"template": map[string]any{
				"metadata": map[string]any{
					"name": g.Name + "-{{.name}}-" + a.Name,
				},
				"spec": map[string]any{
					"project": "default",
					"source": map[string]any{
						"repoURL":        RepoURL,
						"targetRevision": "HEAD",
						"path":           "groups/" + g.Name + "/" + a.Namespace + "/" + a.Name,
					},
					"destination": map[string]any{
						"server":    "{{.server}}",
						"namespace": a.Namespace,
					},
					"syncPolicy": map[string]any{
						"automated": map[string]any{
							"prune":    a.Prune,
							"selfHeal": true,
						},
						"syncOptions": syncOptions,
						// An app can sync before the namespaces Application creates its namespace.
						// The retry gives the namespace time to appear.
						"retry": map[string]any{
							"limit": 5,
							"backoff": map[string]any{
								"duration":    "30s",
								"factor":      2,
								"maxDuration": "5m",
							},
						},
					},
				},
			},
		},
	}
}

// Marshal returns the YAML of Build(g, a).
func Marshal(g meta.Group, a App) ([]byte, error) {
	return yaml.Marshal(Build(g, a))
}
