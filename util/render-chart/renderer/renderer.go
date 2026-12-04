package renderer

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/fergalhk-lab/core-infrastructure/util/render-chart/config"
)

// helmArgs builds the helm template arguments for cfg. It adds --values only when cfg has a values file.
func helmArgs(cfg *config.Config) []string {
	args := []string{"template", cfg.Name}
	switch {
	case cfg.Chart.IsLocal():
		args = append(args, cfg.Chart.Source)
	case cfg.Chart.IsOCI():
		args = append(args, strings.TrimSuffix(cfg.Chart.Source, "/")+"/"+cfg.ChartName(), "--version", cfg.Chart.Version)
	default:
		args = append(args, cfg.ChartName(), "--repo", cfg.Chart.Source, "--version", cfg.Chart.Version)
	}
	args = append(args, "--namespace", cfg.GetNamespace(), "--include-crds")
	if cfg.ValuesPath != "" {
		args = append(args, "--values", cfg.ValuesPath)
	}
	return args
}

// resolveValuesPath returns a copy of cfg with an absolute ValuesPath.
// Helm runs in ConfigDir for a local chart. A relative values path would then resolve twice.
func resolveValuesPath(cfg *config.Config) (*config.Config, error) {
	resolved := *cfg
	if cfg.ValuesPath == "" {
		return &resolved, nil
	}
	abs, err := filepath.Abs(cfg.ValuesPath)
	if err != nil {
		return nil, fmt.Errorf("resolving values path: %w", err)
	}
	resolved.ValuesPath = abs
	return &resolved, nil
}

// Render runs helm template and writes the output to w. For a local chart, it first runs
// helm dependency build. Helm stderr stays on os.Stderr.
func Render(cfg *config.Config, w io.Writer) error {
	cfg, err := resolveValuesPath(cfg)
	if err != nil {
		return err
	}

	var workDir string
	switch {
	case cfg.Chart.IsLocal():
		log.Printf(">>> Rendering local chart %s as release %q in namespace %q",
			cfg.Chart.Source, cfg.Name, cfg.GetNamespace())
		workDir = cfg.ConfigDir
		build := exec.Command("helm", "dependency", "build", cfg.Chart.Source)
		build.Dir = workDir
		build.Stdout = os.Stderr
		build.Stderr = os.Stderr
		if err := build.Run(); err != nil {
			return fmt.Errorf("helm dependency build: %w", err)
		}
	case cfg.Chart.IsOCI():
		log.Printf(">>> Rendering OCI chart %s/%s version %s as release %q in namespace %q",
			strings.TrimSuffix(cfg.Chart.Source, "/"), cfg.ChartName(), cfg.Chart.Version, cfg.Name, cfg.GetNamespace())
	default:
		log.Printf(">>> Rendering %s version %s as release %q in namespace %q",
			cfg.ChartName(), cfg.Chart.Version, cfg.Name, cfg.GetNamespace())
	}

	cmd := exec.Command("helm", helmArgs(cfg)...)
	cmd.Dir = workDir
	cmd.Stdout = w
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("helm template: %w", err)
	}
	return nil
}
