// Package render writes the ApplicationSets for one group.
package render

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/fergalhk-lab/core-infrastructure/util/render-chart/config"
	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/appset"
	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/meta"
)

// Options sets the paths and the revision of a render.
type Options struct {
	RepoRoot       string // absolute path of the repository root
	DeploymentsDir string
	OutputDir      string
	Revision       string // core-infrastructure commit SHA
}

// Group reads each directory <DeploymentsDir>/<group>/<app>/.
// Each directory must hold a config.yaml.
// For each app, Group writes <OutputDir>/appsets/<group>-<app>.yaml.
// Group skips plain files in the group directory.
// A missing group directory is not an error.
// seen maps each ApplicationSet name to the "group/app" that produced it.
// The caller passes one map to all Group calls of a run.
// Group fails when two apps give the same ApplicationSet name.
// Group handles the apps in sorted order and stops at the first error.
func Group(o Options, g meta.Group, seen map[string]string) error {
	groupDir := filepath.Join(o.DeploymentsDir, g.Name)
	entries, err := os.ReadDir(groupDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("group %q: reading group directory: %w", g.Name, err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if err := renderApp(o, g, entry.Name(), seen); err != nil {
			return fmt.Errorf("group %q: %s: %w", g.Name, entry.Name(), err)
		}
	}
	return nil
}

func renderApp(o Options, g meta.Group, dir string, seen map[string]string) error {
	cfg, err := config.ParseConfig(filepath.Join(o.DeploymentsDir, g.Name, dir, "config.yaml"))
	if err != nil {
		return err
	}

	asName := appset.Name(g, cfg.Name)
	source := g.Name + "/" + cfg.Name
	if prev, ok := seen[asName]; ok {
		return fmt.Errorf("ApplicationSet name %q is used by both %s and %s", asName, prev, source)
	}
	seen[asName] = source

	chart, err := chartOf(o.RepoRoot, cfg)
	if err != nil {
		return err
	}
	valuesFile := ""
	if cfg.ValuesPath != "" {
		valuesFile, err = repoPath(o.RepoRoot, cfg.ValuesPath)
		if err != nil {
			return fmt.Errorf("values file: %w", err)
		}
	}

	appSetYAML, err := appset.Marshal(g, appset.App{
		Name:                     cfg.Name,
		Namespace:                cfg.GetNamespace(),
		Prune:                    cfg.GetPrune(),
		RespectIgnoreDifferences: cfg.GetRespectIgnoreDifferences(),
		Chart:                    chart,
		ValuesFile:               valuesFile,
	}, o.Revision)
	if err != nil {
		return fmt.Errorf("building ApplicationSet: %w", err)
	}
	return writeFile(filepath.Join(o.OutputDir, "appsets", asName+".yaml"), appSetYAML)
}

// chartOf converts the chart settings of cfg to an appset.Chart.
// A local chart gets only Path. A remote chart gets RepoURL, Name and Version.
func chartOf(repoRoot string, cfg *config.Config) (appset.Chart, error) {
	switch {
	case cfg.Chart.IsLocal():
		path, err := repoPath(repoRoot, filepath.Join(cfg.ConfigDir, cfg.Chart.Source))
		if err != nil {
			return appset.Chart{}, fmt.Errorf("chart source %q: %w", cfg.Chart.Source, err)
		}
		return appset.Chart{Path: path}, nil
	case cfg.Chart.IsOCI():
		url := strings.TrimSuffix(strings.TrimPrefix(cfg.Chart.Source, "oci://"), "/")
		return appset.Chart{RepoURL: url, Name: cfg.ChartName(), Version: cfg.Chart.Version}, nil
	default:
		return appset.Chart{RepoURL: cfg.Chart.Source, Name: cfg.ChartName(), Version: cfg.Chart.Version}, nil
	}
}

// repoPath returns path relative to repoRoot, with forward slashes.
// It fails when path is outside repoRoot.
func repoPath(repoRoot, path string) (string, error) {
	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		return "", err
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path is outside the repository")
	}
	return filepath.ToSlash(rel), nil
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}
