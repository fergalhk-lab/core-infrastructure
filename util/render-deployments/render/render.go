// Package render writes the ApplicationSet and the manifests for one group.
package render

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/fergalhk-lab/core-infrastructure/util/render-chart/config"
	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/appset"
	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/meta"
)

// ChartFunc renders one chart config to w. main passes renderer.Render.
type ChartFunc func(cfg *config.Config, w io.Writer) error

// Group writes <outputDir>/appsets/<group>.yaml. For each
// <deploymentsDir>/<group>/charts/<app>.yaml, it also writes
// <outputDir>/groups/<group>/<app>/manifest.yaml.
// A missing group directory or charts directory is not an error.
// Group renders the charts in sorted order and stops at the first error.
func Group(deploymentsDir, outputDir string, g meta.Group, renderChart ChartFunc) error {
	appSetYAML, err := appset.Marshal(g)
	if err != nil {
		return fmt.Errorf("group %q: building ApplicationSet: %w", g.Name, err)
	}
	appSetPath := filepath.Join(outputDir, "appsets", g.Name+".yaml")
	if err := writeFile(appSetPath, appSetYAML); err != nil {
		return fmt.Errorf("group %q: %w", g.Name, err)
	}

	chartsDir := filepath.Join(deploymentsDir, g.Name, "charts")
	entries, err := os.ReadDir(chartsDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("group %q: reading charts directory: %w", g.Name, err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			return fmt.Errorf("found directory %q in charts dir", entry.Name())
		}
		if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".yaml" {
			continue
		}
		cfgPath := filepath.Join(chartsDir, entry.Name())
		if err := renderApp(cfgPath, outputDir, g.Name, renderChart); err != nil {
			return fmt.Errorf("group %q: %s: %w", g.Name, entry.Name(), err)
		}
	}
	return nil
}

func renderApp(cfgPath, outputDir, group string, renderChart ChartFunc) error {
	cfg, err := config.ParseConfig(cfgPath)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if cfg.CreateNamespace() {
		fmt.Fprintf(&buf, "apiVersion: v1\nkind: Namespace\nmetadata:\n  name: %s\n  annotations:\n    argocd.argoproj.io/sync-options: Prune=false\n---\n", cfg.GetNamespace())
	}
	if err := renderChart(cfg, &buf); err != nil {
		return fmt.Errorf("rendering chart: %w", err)
	}

	app := strings.TrimSuffix(filepath.Base(cfgPath), ".yaml")
	return writeFile(filepath.Join(outputDir, "groups", group, app, "manifest.yaml"), buf.Bytes())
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
