package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"sigs.k8s.io/yaml"
)

// ErrNameMismatch means that the directory name of config.yaml is not the name in the file.
var ErrNameMismatch = errors.New("directory name does not match name")

// ErrInvalidNamespace means that namespace is not a DNS label.
var ErrInvalidNamespace = errors.New("invalid namespace")

var dnsLabel = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

type Config struct {
	Name      string      `json:"name"`
	Chart     ChartConfig `json:"chart"`
	Namespace string      `json:"namespace"` // defaults to Name. It sets the Helm namespace and the output directory.
	// SyncOptions sets the sync policy of the Application. Only render-deployments reads it.
	// SyncOptions.Prune sets syncPolicy.automated.prune of the Application.
	// SyncOptions.RespectIgnoreDifferences adds the sync option RespectIgnoreDifferences=true.
	SyncOptions SyncOptions `json:"syncOptions"`
	// ConfigDir is the directory containing the config file. ParseConfig sets it.
	ConfigDir string `json:"-"`
	// ValuesPath is the path of values.yaml next to the config file. It is empty when that file does not exist. ParseConfig sets it.
	ValuesPath string `json:"-"`
}

type SyncOptions struct {
	Prune *bool `json:"prune"`
	// RespectIgnoreDifferences makes a sync keep the live value of each field that an ignoreDifferences rule names.
	// For an array path, the sync keeps the complete live array. For this reason it is off by default.
	RespectIgnoreDifferences *bool `json:"respectIgnoreDifferences"`
}

// GetPrune returns SyncOptions.Prune, or true when it is nil.
func (c *Config) GetPrune() bool {
	if c.SyncOptions.Prune == nil {
		return true
	}
	return *c.SyncOptions.Prune
}

// GetRespectIgnoreDifferences returns SyncOptions.RespectIgnoreDifferences, or false when it is nil.
func (c *Config) GetRespectIgnoreDifferences() bool {
	if c.SyncOptions.RespectIgnoreDifferences == nil {
		return false
	}
	return *c.SyncOptions.RespectIgnoreDifferences
}

type ChartConfig struct {
	Source  string `json:"source"`
	Version string `json:"version"`
	Name    string `json:"name"`
}

// IsOCI reports whether the chart source is an OCI registry path (oci://...).
func (c *ChartConfig) IsOCI() bool {
	return strings.HasPrefix(c.Source, "oci://")
}

// IsLocal reports whether the chart source is a local filesystem path rather
// than a Helm repository URL or an OCI registry path.
func (c *ChartConfig) IsLocal() bool {
	return !c.IsOCI() && !strings.HasPrefix(c.Source, "http://") && !strings.HasPrefix(c.Source, "https://")
}

// ChartName returns the chart name, falling back to the release name if not set.
func (c *Config) ChartName() string {
	if c.Chart.Name != "" {
		return c.Chart.Name
	}
	return c.Name
}

func (c *Config) GetNamespace() string {
	if c.Namespace != "" {
		return c.Namespace
	}

	return c.Name
}

// ParseConfig reads and validates the config file at path.
func ParseConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.UnmarshalStrict(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if cfg.Name == "" || cfg.Chart.Source == "" {
		return nil, fmt.Errorf("config missing required fields: name and chart.source must be set")
	}
	if !cfg.Chart.IsLocal() && cfg.Chart.Version == "" {
		return nil, fmt.Errorf("config missing required fields: chart.version must be set for remote charts")
	}

	if cfg.Namespace != "" && (len(cfg.Namespace) > 63 || !dnsLabel.MatchString(cfg.Namespace)) {
		return nil, fmt.Errorf("%w: %q must be a DNS label of 63 characters or fewer", ErrInvalidNamespace, cfg.Namespace)
	}

	dirName := filepath.Base(filepath.Dir(path))
	if dirName != cfg.Name {
		return nil, fmt.Errorf("%w: got %q, expected %q", ErrNameMismatch, dirName, cfg.Name)
	}

	cfg.ConfigDir = filepath.Dir(path)
	valuesPath := filepath.Join(cfg.ConfigDir, "values.yaml")
	if _, err := os.Stat(valuesPath); err == nil {
		cfg.ValuesPath = valuesPath
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("checking values file: %w", err)
	}
	return &cfg, nil
}
