// Command readmeart draws the SVG graphics used by README.md and README.en.md.
//
//	go run ./tools/readmeart
package main

import (
	"log"
	"os"
	"path/filepath"
)

const outDir = "assets/readme"

// run works relative to the repository root.
func run(root string) error {
	dir := filepath.Join(root, outDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, svg := range render() {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(svg), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run("."); err != nil {
		log.Fatal(err)
	}
}
