// Command render-deployments writes the ApplicationSets of the deployments layout.
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/meta"
	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/render"
)

func main() {
	deploymentsDir := flag.String("deployments", "", "path to the deployments directory (required)")
	outputDir := flag.String("output", "", "path to the output directory (required)")
	revision := flag.String("revision", "", "core-infrastructure commit SHA that the ApplicationSets pin (required)")
	flag.Parse()

	if *deploymentsDir == "" || *outputDir == "" || *revision == "" {
		flag.Usage()
		os.Exit(1)
	}

	absDeployments, err := filepath.Abs(*deploymentsDir)
	if err != nil {
		log.Fatalf("Error: %s", err)
	}
	opts := render.Options{
		RepoRoot:       filepath.Dir(absDeployments),
		DeploymentsDir: *deploymentsDir,
		OutputDir:      *outputDir,
		Revision:       *revision,
	}

	m, err := meta.Load(*deploymentsDir)
	if err != nil {
		log.Fatalf("Error: %s", err)
	}

	seen := map[string]string{}
	for _, g := range m.Groups {
		if err := render.Group(opts, g, seen); err != nil {
			log.Fatalf("Error: %s", err)
		}
	}
}
