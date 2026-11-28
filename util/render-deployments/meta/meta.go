// Package meta parses and checks deployments/meta.yaml.
package meta

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"sigs.k8s.io/yaml"
)

var nameRe = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

const maxNameLen = 63

// Meta is the content of meta.yaml.
type Meta struct {
	Groups []Group `json:"groups"`
}

// Group is a set of apps deployed to the clusters that match ClusterSelector.
type Group struct {
	Name            string         `json:"name"`
	ClusterSelector map[string]any `json:"clusterSelector"`
}

// Parse decodes meta.yaml strictly (unknown keys are an error) and validates it.
func Parse(data []byte) (*Meta, error) {
	var m Meta
	if err := yaml.UnmarshalStrict(data, &m); err != nil {
		return nil, fmt.Errorf("decoding meta.yaml: %w", err)
	}
	if len(m.Groups) == 0 {
		return nil, fmt.Errorf("meta.yaml must list at least one group")
	}
	seen := map[string]bool{}
	for i, g := range m.Groups {
		if len(g.Name) > maxNameLen || !nameRe.MatchString(g.Name) {
			return nil, fmt.Errorf("group %d: invalid name %q", i, g.Name)
		}
		if seen[g.Name] {
			return nil, fmt.Errorf("duplicate group name %q", g.Name)
		}
		seen[g.Name] = true
		if err := validateSelector(g.ClusterSelector); err != nil {
			return nil, fmt.Errorf("group %q: %w", g.Name, err)
		}
	}
	return &m, nil
}

func validateSelector(sel map[string]any) error {
	if sel == nil {
		return fmt.Errorf("clusterSelector is required")
	}
	nonEmpty := false
	for k, v := range sel {
		switch k {
		case "matchLabels":
			labels, ok := v.(map[string]any)
			if !ok {
				return fmt.Errorf("matchLabels must be a map")
			}
			nonEmpty = nonEmpty || len(labels) > 0
		case "matchExpressions":
			exprs, ok := v.([]any)
			if !ok {
				return fmt.Errorf("matchExpressions must be a list")
			}
			nonEmpty = nonEmpty || len(exprs) > 0
		default:
			return fmt.Errorf("unknown clusterSelector key %q", k)
		}
	}
	if !nonEmpty {
		return fmt.Errorf("clusterSelector needs at least one matchLabels or matchExpressions entry")
	}
	return nil
}

// CheckDirs returns an error if deploymentsDir contains a directory that m does not list as a group.
func (m *Meta) CheckDirs(deploymentsDir string) error {
	entries, err := os.ReadDir(deploymentsDir)
	if err != nil {
		return fmt.Errorf("reading %s: %w", deploymentsDir, err)
	}
	listed := map[string]bool{}
	for _, g := range m.Groups {
		listed[g.Name] = true
	}
	for _, e := range entries {
		if e.IsDir() && !listed[e.Name()] {
			return fmt.Errorf("directory %q is not listed as a group in meta.yaml", e.Name())
		}
	}
	return nil
}

// Load reads <deploymentsDir>/meta.yaml, then calls Parse and CheckDirs.
func Load(deploymentsDir string) (*Meta, error) {
	data, err := os.ReadFile(filepath.Join(deploymentsDir, "meta.yaml"))
	if err != nil {
		return nil, fmt.Errorf("reading meta.yaml: %w", err)
	}
	m, err := Parse(data)
	if err != nil {
		return nil, err
	}
	if err := m.CheckDirs(deploymentsDir); err != nil {
		return nil, err
	}
	return m, nil
}
