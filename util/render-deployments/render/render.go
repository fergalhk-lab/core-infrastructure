// Package render writes the ApplicationSets and the manifests for one group.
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

// Group reads each <deploymentsDir>/<group>/charts/<app>.yaml. For each app, it writes
// <outputDir>/appsets/<group>-<app>.yaml and
// <outputDir>/groups/<group>/<namespace>/<app>/manifest.yaml.
// A group without apps gets no ApplicationSet.
// A missing group directory or charts directory is not an error.
// seen maps each ApplicationSet name to the "group/app" that produced it.
// The caller passes one map to all Group calls of a run.
// Group fails when two apps give the same ApplicationSet name.
// Group renders the charts in sorted order and stops at the first error.
func Group(deploymentsDir, outputDir string, g meta.Group, renderChart ChartFunc, seen map[string]string) error {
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
		if err := renderApp(cfgPath, outputDir, g, renderChart, seen); err != nil {
			return fmt.Errorf("group %q: %s: %w", g.Name, entry.Name(), err)
		}
	}
	return nil
}

func renderApp(cfgPath, outputDir string, g meta.Group, renderChart ChartFunc, seen map[string]string) error {
	cfg, err := config.ParseConfig(cfgPath)
	if err != nil {
		return err
	}

	app := strings.TrimSuffix(filepath.Base(cfgPath), ".yaml")
	asName := appset.Name(g, app)
	source := g.Name + "/" + app
	if prev, ok := seen[asName]; ok {
		return fmt.Errorf("ApplicationSet name %q is used by both %s and %s", asName, prev, source)
	}
	seen[asName] = source

	var buf bytes.Buffer
	if err := renderChart(cfg, &buf); err != nil {
		return fmt.Errorf("rendering chart: %w", err)
	}

	namespace := cfg.GetNamespace()
	if err := writeFile(filepath.Join(outputDir, "groups", g.Name, namespace, app, "manifest.yaml"), buf.Bytes()); err != nil {
		return err
	}

	appSetYAML, err := appset.Marshal(g, appset.App{
		Name:                     app,
		Namespace:                namespace,
		Prune:                    cfg.GetPrune(),
		RespectIgnoreDifferences: cfg.GetRespectIgnoreDifferences(),
	})
	if err != nil {
		return fmt.Errorf("building ApplicationSet: %w", err)
	}
	return writeFile(filepath.Join(outputDir, "appsets", asName+".yaml"), appSetYAML)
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
