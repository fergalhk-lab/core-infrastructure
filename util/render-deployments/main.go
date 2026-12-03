// Command render-deployments renders the selector-based deployments layout.
package main

import (
	"flag"
	"log"
	"os"

	"github.com/fergalhk-lab/core-infrastructure/util/render-chart/renderer"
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

	m, err := meta.Load(*deploymentsDir)
	if err != nil {
		log.Fatalf("Error: %s", err)
	}

	seen := map[string]string{}
	for _, g := range m.Groups {
		if err := render.Group(*deploymentsDir, *outputDir, g, renderer.Render, seen); err != nil {
			log.Fatalf("Error: %s", err)
		}
	}
}
