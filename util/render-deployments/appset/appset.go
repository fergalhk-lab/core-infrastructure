// Package appset builds the ArgoCD ApplicationSet for a deployment group.
package appset

import (
	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/meta"
	"sigs.k8s.io/yaml"
)

// RepoURL is the Git repository that holds the deployments.
const RepoURL = "https://github.com/fergalhk-lab/k8s-deployments"

// Build returns the ApplicationSet for g as a plain data structure.
// The {{ }} strings are ArgoCD templates. They are kept as literal text.
func Build(g meta.Group) map[string]any {
	return map[string]any{
		"apiVersion": "argoproj.io/v1alpha1",
		"kind":       "ApplicationSet",
		"metadata": map[string]any{
			"name":      g.Name,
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
					"matrix": map[string]any{
						"generators": []any{
							map[string]any{
								"clusters": map[string]any{
									"selector": g.ClusterSelector,
								},
							},
							map[string]any{
								"git": map[string]any{
									"repoURL":  RepoURL,
									"revision": "HEAD",
									"directories": []any{
										map[string]any{"path": "groups/" + g.Name + "/*/*"},
									},
								},
							},
						},
					},
				},
			},
			"template": map[string]any{
				"metadata": map[string]any{
					"name": g.Name + "-{{.name}}-{{.path.basename}}",
				},
				"spec": map[string]any{
					"project": "default",
					"source": map[string]any{
						"repoURL":        RepoURL,
						"targetRevision": "HEAD",
						"path":           "{{.path.path}}",
					},
					"destination": map[string]any{
						"server": "{{.server}}",
						// Path segments: groups, {group}, {namespace}, {app}.
						"namespace": "{{index .path.segments 2}}",
					},
					"syncPolicy": map[string]any{
						"automated": map[string]any{
							"prune":    true,
							"selfHeal": true,
						},
						"syncOptions": []any{"ServerSideApply=true"},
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

// Marshal returns the YAML of Build(g).
func Marshal(g meta.Group) ([]byte, error) {
	return yaml.Marshal(Build(g))
}
