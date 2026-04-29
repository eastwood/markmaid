package main

import (
	"bytes"
	"embed"
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

const (
	defaultTheme    = "dark"
	defaultMaxWidth = 1200
	mmdcBinary      = "mmdc"
	mmdcScale       = "3"
	darkBg          = "#0d1117"
	lightBg         = "#ffffff"
	darkMmdTheme    = "dark"
	lightMmdTheme   = "default"
	tmpDirPrefix    = "markmaid-mermaid-*"
	mmdInputFile    = "diagram.mmd"
	mmdOutputFile   = "diagram.png"
)

const (
	placeholderCSS  = "{{CSS}}"
	placeholderBody = "{{BODY}}"
	placeholderVars = "{{VARS}}"
)

const (
	tmplPage     = "page.html"
	tmplStyle    = "style.css"
	tmplDarkCSS  = "dark.css"
	tmplLightCSS = "light.css"
)

//go:embed templates/*
var templates embed.FS

var mermaidBlockRe = regexp.MustCompile("(?s)```mermaid\n(.*?)```")

func mustRead(name string) string {
	b, err := templates.ReadFile("templates/" + name)
	if err != nil {
		panic(fmt.Sprintf("markmaid: missing embedded template %s: %v", name, err))
	}
	return string(b)
}

func main() {
	theme := flag.String("theme", defaultTheme, "Theme: dark or light")
	maxWidth := flag.Int("max-width", defaultMaxWidth, "Max viewport width in pixels")
	flag.Parse()

	src, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "markmaid: read stdin: %v\n", err)
		os.Exit(1)
	}

	hasMmdc := hasMmdc()
	processed := mermaidBlockRe.ReplaceAllFunc(src, func(match []byte) []byte {
		inner := mermaidBlockRe.FindSubmatch(match)
		if len(inner) < 2 {
			return match
		}
		mmdSrc := inner[1]

		if !hasMmdc {
			return match
		}

		img, err := renderMermaid(mmdSrc, *theme)
		if err != nil {
			fmt.Fprintf(os.Stderr, "markmaid: mmdc failed: %v\n", err)
			return match
		}
		encoded := base64.StdEncoding.EncodeToString(img)
		return fmt.Appendf(nil, `<div class="mermaid-diagram"><img src="data:image/png;base64,%s" /></div>`, encoded)
	})

	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)

	var buf bytes.Buffer
	if err := md.Convert(processed, &buf); err != nil {
		fmt.Fprintf(os.Stderr, "markmaid: render: %v\n", err)
		os.Exit(1)
	}

	css := buildCSS(*theme, *maxWidth)
	page := mustRead(tmplPage)
	page = strings.Replace(page, placeholderCSS, css, 1)
	page = strings.Replace(page, placeholderBody, buf.String(), 1)
	fmt.Print(page)
}

func hasMmdc() bool {
	_, err := exec.LookPath(mmdcBinary)
	return err == nil
}

func renderMermaid(src []byte, theme string) ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", tmpDirPrefix)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	inFile := filepath.Join(tmpDir, mmdInputFile)
	outFile := filepath.Join(tmpDir, mmdOutputFile)

	if err := os.WriteFile(inFile, src, 0644); err != nil {
		return nil, err
	}

	bg := darkBg
	mmdTheme := darkMmdTheme
	if theme == "light" {
		bg = lightBg
		mmdTheme = lightMmdTheme
	}

	cmd := exec.Command(mmdcBinary,
		"-i", inFile,
		"-o", outFile,
		"-b", bg,
		"-t", mmdTheme,
		"--scale", mmdcScale,
	)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(outFile)
}

func buildCSS(theme string, maxWidth int) string {
	varsFile := tmplDarkCSS
	if theme == "light" {
		varsFile = tmplLightCSS
	}
	vars := mustRead(varsFile)
	css := mustRead(tmplStyle)
	css = strings.Replace(css, placeholderVars, vars, 1)
	css += "\nbody { max-width: " + strconv.Itoa(maxWidth) + "px; }"
	return css
}
