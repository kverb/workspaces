package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

type DockerfileData struct {
	Sections []string
}

func main() {
	var stubPaths []string
	flag.Func("stub", "Path to a Dockerfile stub", func(stubPath string) error {
		stubPaths = append(stubPaths, stubPath)
		return nil
	})
	
	// Default base is usually your templates/base.dockerfile.tmpl
	basePath := flag.String("base", "templates/base.dockerfile.tmpl", "The master template that contains the Arch Linux setup")
	target := flag.String("target", "", "Generate a specific variant only (e.g. 'node')")
	flag.Parse()

	if *target == "" {
		generateAll(*basePath)
	} else {
		// Individual mode
		variantPath := filepath.Join("templates", *target+".dockerfile.tmpl")
		outputPath := filepath.Join("Dockerfiles", strings.Title(*target)+".Dockerfile")
		generateFile(*basePath, outputPath, append(stubPaths, variantPath))
	}
}

func generateAll(baseTmplPath string) {
	templateDir := "templates"
	outputDir := "Dockerfiles"

	os.MkdirAll(outputDir, 0755)

	// We look for all templates EXCEPT the base template itself
	files, _ := filepath.Glob(filepath.Join(templateDir, "*.tmpl"))

	for _, variantTmpl := range files {
		// Skip the base template so we don't nest it inside itself
		if filepath.Base(variantTmpl) == filepath.Base(baseTmplPath) {
			// Generate the "Base" image (workspaces:latest)
			generateFile(baseTmplPath, filepath.Join(outputDir, "Dockerfile"), []string{})
			continue
		}

		// Prepare Naming
		baseName := filepath.Base(variantTmpl)
		workspaceType := strings.Split(baseName, ".")[0]
		outName := fmt.Sprintf("%s.Dockerfile", strings.Title(workspaceType))
		finalOutputPath := filepath.Join(outputDir, outName)

		// CRITICAL: We use baseTmplPath as the skeleton, 
		// and variantTmpl as a "Section" (stub) to be injected.
		generateFile(baseTmplPath, finalOutputPath, []string{variantTmpl})
	}
}

func generateFile(baseTmplPath, outPath string, sectionPaths []string) {
	var sections []string
	for _, path := range sectionPaths {
		content, err := os.ReadFile(path)
		if err != nil {
			log.Printf("Warning: could not read section file %s: %v", path, err)
			continue
		}
		sections = append(sections, string(content))
	}

	data := DockerfileData{Sections: sections}

	tmpl, err := template.ParseFiles(baseTmplPath)
	if err != nil {
		log.Fatalf("failed to parse base template %s: %v", baseTmplPath, err)
	}

	outputFile, err := os.Create(outPath)
	if err != nil {
		log.Fatalf("failed to create output file %s: %v", outPath, err)
	}
	defer outputFile.Close()

	if err := tmpl.Execute(outputFile, data); err != nil {
		log.Fatalf("failed to execute template: %v", err)
	}

	log.Printf("✓ Generated: %s", outPath)
}
