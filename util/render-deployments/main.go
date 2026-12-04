// Command render-deployments writes the ApplicationSets of the deployments layout.
package main

import (
	"flag"
	"log"
	"os"

	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/meta"
	"github.com/fergalhk-lab/core-infrastructure/util/render-deployments/render"
)

func main() {
	deploymentsDir := flag.String("deployments", "", "path to the deployments directory (required)")
	outputDir := flag.String("output", "", "path to the output directory (required)")
	flag.Parse()

	if *deploymentsDir == "" || *outputDir == "" {
		flag.Usage()
		os.Exit(1)
	}

	if err := run(*deploymentsDir, *outputDir); err != nil {
		log.Fatalf("Error: %s", err)
	}
}

// run writes one ApplicationSet for each app below deploymentsDir into outputDir.
// The working directory is the repository root. `go run ./util/render-deployments` works only from there.
// Paths in the ApplicationSets are relative to the repository root.
func run(deploymentsDir, outputDir string) error {
	repoRoot, err := os.Getwd()
	if err != nil {
		return err
	}
	opts := render.Options{
		RepoRoot:       repoRoot,
		DeploymentsDir: deploymentsDir,
		OutputDir:      outputDir,
	}

	m, err := meta.Load(deploymentsDir)
	if err != nil {
		return err
	}

	seen := map[string]string{}
	for _, g := range m.Groups {
		if err := render.Group(opts, g, seen); err != nil {
			return err
		}
	}
	return nil
}
