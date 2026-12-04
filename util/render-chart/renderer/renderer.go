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
	"sigs.k8s.io/yaml"
)

// helmArgs builds the helm template arguments for cfg. It adds --values only when cfg has a values file.
// Helm runs in ConfigDir for a local chart. A relative values path would resolve against ConfigDir,
// not against the working directory of this process. For this reason helmArgs makes the path absolute.
func helmArgs(cfg *config.Config) ([]string, error) {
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
		valuesPath, err := filepath.Abs(cfg.ValuesPath)
		if err != nil {
			return nil, fmt.Errorf("resolving values path: %w", err)
		}
		args = append(args, "--values", valuesPath)
	}
	return args, nil
}

// chartFile holds the fields of a Chart.yaml that the renderer reads.
type chartFile struct {
	Dependencies []struct {
		Repository string `json:"repository"`
	} `json:"dependencies"`
}

// dependencyRepositories returns the HTTP and HTTPS repository URLs of the dependencies in chartYAML.
// Helm must know these repositories before helm dependency build can run. It skips file:// and oci://
// repositories, because Helm does not need a repository entry for them. It returns each URL one time.
func dependencyRepositories(chartYAML []byte) ([]string, error) {
	var chart chartFile
	if err := yaml.Unmarshal(chartYAML, &chart); err != nil {
		return nil, fmt.Errorf("parse Chart.yaml: %w", err)
	}
	var repos []string
	seen := map[string]bool{}
	for _, dep := range chart.Dependencies {
		r := dep.Repository
		if !strings.HasPrefix(r, "https://") && !strings.HasPrefix(r, "http://") {
			continue
		}
		if seen[r] {
			continue
		}
		seen[r] = true
		repos = append(repos, r)
	}
	return repos, nil
}

// runHelm runs helm with args in dir and env. Helm output goes to os.Stderr.
func runHelm(dir string, env []string, args ...string) error {
	cmd := exec.Command("helm", args...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// prepareLocalChart makes a temporary Helm repository config and cache, adds the dependency
// repositories of the local chart to it, and runs helm dependency build. It returns the
// environment for the later helm commands. The caller must remove tmpDir.
// The user's own Helm config does not change.
func prepareLocalChart(cfg *config.Config, tmpDir string) ([]string, error) {
	chartDir := filepath.Join(cfg.ConfigDir, cfg.Chart.Source)
	chartYAML, err := os.ReadFile(filepath.Join(chartDir, "Chart.yaml"))
	if err != nil {
		return nil, fmt.Errorf("read Chart.yaml of %s: %w", cfg.Name, err)
	}
	repos, err := dependencyRepositories(chartYAML)
	if err != nil {
		return nil, fmt.Errorf("chart of %s: %w", cfg.Name, err)
	}

	env := append(os.Environ(),
		"HELM_REPOSITORY_CONFIG="+filepath.Join(tmpDir, "repositories.yaml"),
		"HELM_REPOSITORY_CACHE="+filepath.Join(tmpDir, "cache"),
	)
	for i, repo := range repos {
		if err := runHelm(cfg.ConfigDir, env, "repo", "add", fmt.Sprintf("dep-%d", i), repo); err != nil {
			return nil, fmt.Errorf("helm repo add %s: %w", repo, err)
		}
	}
	if err := runHelm(cfg.ConfigDir, env, "dependency", "build", cfg.Chart.Source); err != nil {
		return nil, fmt.Errorf("helm dependency build: %w", err)
	}
	return env, nil
}

// Render runs helm template and writes the output to w. For a local chart, it first adds the
// dependency repositories to a temporary Helm config and runs helm dependency build.
// Helm stderr stays on os.Stderr.
func Render(cfg *config.Config, w io.Writer) error {
	args, err := helmArgs(cfg)
	if err != nil {
		return err
	}

	var workDir string
	var env []string
	switch {
	case cfg.Chart.IsLocal():
		log.Printf(">>> Rendering local chart %s as release %q in namespace %q",
			cfg.Chart.Source, cfg.Name, cfg.GetNamespace())
		workDir = cfg.ConfigDir
		tmpDir, err := os.MkdirTemp("", "render-chart-helm-")
		if err != nil {
			return fmt.Errorf("make temporary Helm directory: %w", err)
		}
		defer os.RemoveAll(tmpDir)
		env, err = prepareLocalChart(cfg, tmpDir)
		if err != nil {
			return err
		}
	case cfg.Chart.IsOCI():
		log.Printf(">>> Rendering OCI chart %s/%s version %s as release %q in namespace %q",
			strings.TrimSuffix(cfg.Chart.Source, "/"), cfg.ChartName(), cfg.Chart.Version, cfg.Name, cfg.GetNamespace())
	default:
		log.Printf(">>> Rendering %s version %s as release %q in namespace %q",
			cfg.ChartName(), cfg.Chart.Version, cfg.Name, cfg.GetNamespace())
	}

	cmd := exec.Command("helm", args...)
	cmd.Dir = workDir
	cmd.Env = env
	cmd.Stdout = w
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("helm template: %w", err)
	}
	return nil
}
