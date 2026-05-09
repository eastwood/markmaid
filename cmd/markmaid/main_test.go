package main

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"text/template"
)

func TestGenerateStyleGuide(t *testing.T) {
	// Create output directory
	outputDir := "test-output"
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		t.Fatalf("failed to create output directory: %v", err)
	}

	// Build the binary first
	binPath := filepath.Join("..", "..", "bin", "markmaid")
	cmd := exec.Command("go", "build", "-o", binPath, ".")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build binary: %v", err)
	}

	// Test cases: markdown file and theme combinations
	testCases := []struct {
		name  string
		file  string
		theme string
	}{
		{"tables-dark", "testdata/tables.md", "dark"},
		{"tables-light", "testdata/tables.md", "light"},
		{"tasklists-dark", "testdata/tasklists.md", "dark"},
		{"tasklists-light", "testdata/tasklists.md", "light"},
		{"formatting-dark", "testdata/formatting.md", "dark"},
		{"formatting-light", "testdata/formatting.md", "light"},
		{"lists-dark", "testdata/lists.md", "dark"},
		{"lists-light", "testdata/lists.md", "light"},
		{"mermaid-dark", "testdata/mermaid.md", "dark"},
		{"mermaid-light", "testdata/mermaid.md", "light"},
		{"full-dark", "../../example.md", "dark"},
		{"full-light", "../../example.md", "light"},
	}

	results := make([]TestResult, 0, len(testCases))

	for _, tc := range testCases {
		// Read markdown file
		md, err := ioutil.ReadFile(tc.file)
		if err != nil {
			t.Errorf("failed to read %s: %v", tc.file, err)
			continue
		}

		// Run markmaid CLI
		cmd := exec.Command(binPath, "--theme", tc.theme)
		cmd.Stdin = bytes.NewReader(md)
		var out bytes.Buffer
		cmd.Stdout = &out

		if err := cmd.Run(); err != nil {
			t.Errorf("failed to render %s: %v", tc.name, err)
			continue
		}

		// Write output HTML
		outputFile := filepath.Join(outputDir, tc.name+".html")
		if err := ioutil.WriteFile(outputFile, out.Bytes(), 0644); err != nil {
			t.Errorf("failed to write %s: %v", outputFile, err)
			continue
		}

		// Extract title from markdown for display
		title := extractTitle(md)

		results = append(results, TestResult{
			Name:  tc.name,
			Title: title,
			File:  tc.name + ".html",
		})

		t.Logf("✓ Generated %s", tc.name)
	}

	// Generate index.html
	indexFile := filepath.Join(outputDir, "index.html")
	if err := generateIndex(indexFile, results); err != nil {
		t.Errorf("failed to generate index: %v", err)
	}

	t.Logf("✓ Generated index.html at %s", indexFile)

	// Open in browser
	openBrowser(indexFile)
}

type TestResult struct {
	Name  string
	Title string
	File  string
}

func extractTitle(md []byte) string {
	lines := strings.Split(string(md), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}
	return "Test Document"
}

func generateIndex(filename string, results []TestResult) error {
	// Sort results by name
	sort.Slice(results, func(i, j int) bool {
		return results[i].Name < results[j].Name
	})

	htmlTemplate := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Markmaid Style Guide</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            background: #f5f5f5;
            padding: 20px;
        }
        header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 40px 20px;
            margin-bottom: 40px;
            border-radius: 8px;
            text-align: center;
        }
        header h1 {
            font-size: 2.5em;
            margin-bottom: 10px;
        }
        header p {
            font-size: 1.1em;
            opacity: 0.9;
        }
        .container {
            max-width: 1400px;
            margin: 0 auto;
        }
        .grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(400px, 1fr));
            gap: 20px;
            margin-bottom: 40px;
        }
        .card {
            background: white;
            border-radius: 8px;
            overflow: hidden;
            box-shadow: 0 2px 8px rgba(0,0,0,0.1);
            transition: transform 0.2s, box-shadow 0.2s;
            height: 100%;
            display: flex;
            flex-direction: column;
        }
        .card:hover {
            transform: translateY(-4px);
            box-shadow: 0 4px 16px rgba(0,0,0,0.15);
        }
        .card-header {
            padding: 20px;
            background: #f8f9fa;
            border-bottom: 2px solid #e9ecef;
        }
        .card-header h3 {
            font-size: 1.3em;
            color: #333;
            margin-bottom: 5px;
        }
        .card-header p {
            font-size: 0.9em;
            color: #666;
        }
        .card-body {
            flex: 1;
            overflow: hidden;
            border: 1px solid #e9ecef;
            margin: 10px;
            border-radius: 4px;
            background: white;
        }
        .card-footer {
            padding: 15px 20px;
            background: #f8f9fa;
            border-top: 1px solid #e9ecef;
        }
        .btn {
            display: inline-block;
            padding: 10px 20px;
            background: #667eea;
            color: white;
            text-decoration: none;
            border-radius: 4px;
            transition: background 0.2s;
            border: none;
            cursor: pointer;
            font-size: 0.95em;
        }
        .btn:hover {
            background: #764ba2;
        }
        iframe {
            width: 100%;
            height: 100%;
            border: none;
        }
        .theme-label {
            display: inline-block;
            padding: 4px 8px;
            border-radius: 3px;
            font-size: 0.75em;
            font-weight: bold;
            margin-left: 10px;
        }
        .theme-label.dark {
            background: #333;
            color: white;
        }
        .theme-label.light {
            background: #fff;
            color: #333;
            border: 1px solid #ccc;
        }
        footer {
            text-align: center;
            padding: 20px;
            color: #666;
            margin-top: 40px;
        }
    </style>
</head>
<body>
    <header>
        <h1>🎨 Markmaid Style Guide</h1>
        <p>Testing markdown rendering with different themes and content types</p>
    </header>
    <div class="container">
        <div class="grid">
{{- range .}}
            <div class="card">
                <div class="card-header">
                    <h3>{{ .Title }}
{{- if contains .Name "dark" }}
                        <span class="theme-label dark">dark</span>
{{- else if contains .Name "light" }}
                        <span class="theme-label light">light</span>
{{- end }}
                    </h3>
                </div>
                <div class="card-body">
                    <iframe src="{{ .File }}" title="{{ .Name }}"></iframe>
                </div>
                <div class="card-footer">
                    <a href="{{ .File }}" class="btn" target="_blank">Open in New Tab</a>
                </div>
            </div>
{{- end }}
        </div>
    </div>
    <footer>
        <p>Generated by markmaid test suite • Run <code>go test ./cmd/markmaid</code> to regenerate</p>
    </footer>
</body>
</html>`

	// Create template with custom function
	tmpl, err := template.New("index").Funcs(template.FuncMap{
		"contains": strings.Contains,
	}).Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %v", err)
	}

	// Write index.html
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create index file: %v", err)
	}
	defer file.Close()

	if err := tmpl.Execute(file, results); err != nil {
		return fmt.Errorf("failed to execute template: %v", err)
	}

	return nil
}

func openBrowser(path string) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		fmt.Printf("Warning: could not get absolute path: %v\n", err)
		return
	}

	// Try common browsers
	browsers := []string{"xdg-open", "open", "start"}
	fileURL := "file://" + absPath

	for _, browser := range browsers {
		cmd := exec.Command(browser, fileURL)
		if err := cmd.Start(); err == nil {
			fmt.Printf("✓ Opened browser: %s\n", fileURL)
			return
		}
	}

	fmt.Printf("Could not open browser automatically. Open manually: %s\n", fileURL)
}
