package renderer

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"

	"github.com/fergalhk-lab/core-infrastructure/util/render-chart/config"
	"sigs.k8s.io/yaml"
)

// Render writes the config values to a temp file, runs helm template, then
// appends any top-level extraObjects as additional YAML documents. Output goes
// to w. Helm stderr stays on os.Stderr.
func Render(cfg *config.Config, w io.Writer) error {
	var valuesYAML []byte
	if cfg.Values == nil {
		valuesYAML = []byte("{}\n")
	} else {
		var err error
		valuesYAML, err = yaml.Marshal(cfg.Values)
		if err != nil {
			return fmt.Errorf("marshaling values: %w", err)
		}
	}

	tmp, createErr := os.CreateTemp("", "render-chart-values-*.yaml")
	if createErr != nil {
		return fmt.Errorf("creating temp file: %w", createErr)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(valuesYAML); err != nil {
		return fmt.Errorf("writing values: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("closing temp file: %w", err)
	}

	args := []string{"template", cfg.Name}
	var workDir string
	if cfg.Chart.IsLocal() {
		log.Printf(">>> Rendering local chart %s as release %q in namespace %q",
			cfg.Chart.Source, cfg.Name, cfg.GetNamespace())
		args = append(args, cfg.Chart.Source)
		workDir = cfg.ConfigDir
	} else {
		log.Printf(">>> Rendering %s version %s as release %q in namespace %q",
			cfg.ChartName(), cfg.Chart.Version, cfg.Name, cfg.GetNamespace())
		args = append(args, cfg.ChartName(), "--repo", cfg.Chart.Source, "--version", cfg.Chart.Version)
	}
	args = append(args, "--namespace", cfg.GetNamespace(), "--include-crds", "--values", tmp.Name())

	cmd := exec.Command("helm", args...)
	cmd.Dir = workDir
	cmd.Stdout = w
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("helm template: %w", err)
	}

	for _, obj := range cfg.ExtraObjects {
		data, err := yaml.Marshal(obj)
		if err != nil {
			return fmt.Errorf("marshaling extra object: %w", err)
		}
		if _, err := fmt.Fprint(w, "---\n"); err != nil {
			return fmt.Errorf("writing extra object separator: %w", err)
		}
		if _, err := w.Write(data); err != nil {
			return fmt.Errorf("writing extra object: %w", err)
		}
	}

	return nil
}
