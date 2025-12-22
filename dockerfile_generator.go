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
	basePath := flag.String("base", "", "Path to a specific template (if empty, generates all)")
	outputPath := flag.String("output", "Dockerfile", "Output path (ignored in bulk mode)")
	flag.Parse()

	// 1. Determine if we are in "Bulk Mode" (no specific base template provided)
	if *basePath == "" {
		generateAll()
	} else {
		// 2. Individual Mode (standard behavior)
		generateFile(*basePath, *outputPath, stubPaths)
	}
}

func generateAll() {
	templateDir := "templates"
	outputDir := "Dockerfiles"

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("failed to create output directory: %v", err)
	}

	files, err := filepath.Glob(filepath.Join(templateDir, "*.tmpl"))
	if err != nil {
		log.Fatalf("failed to scan templates: %v", err)
	}

	if len(files) == 0 {
		log.Println("No .tmpl files found in /templates")
		return
	}

	for _, tmplPath := range files {
		// Example: templates/node.dockerfile.tmpl -> Node.Dockerfile
		baseName := filepath.Base(tmplPath)
		nameParts := strings.Split(baseName, ".")
		workspaceType := nameParts[0]

		// Capitalize first letter
		capitalizedType := strings.Title(workspaceType)
		var outName string;
 		if (nameParts[0] == "base") {
			outName = "Dockerfile"
		} else {
			outName = fmt.Sprintf("%s.Dockerfile", capitalizedType)
		}
		finalOutputPath := filepath.Join(outputDir, outName)

		// For bulk mode, we assume stubs are empty or handled differently
		// If you have specific stubs for bulk mode, you can logic them in here
		generateFile(tmplPath, finalOutputPath, []string{})
	}
}

func generateFile(tmplPath, outPath string, stubs []string) {
	var sections []string
	for _, path := range stubs {
		content, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("failed to read stub '%s': %v", path, err)
		}
		sections = append(sections, string(content))
	}

	data := DockerfileData{Sections: sections}

	tmpl, err := template.ParseFiles(tmplPath)
	if err != nil {
		log.Fatalf("failed to parse template %s: %v", tmplPath, err)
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
