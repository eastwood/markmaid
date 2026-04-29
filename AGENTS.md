# Markmaid — Agent Guidelines

## Principles

1. **Simple** — minimal code, obvious behaviour, no magic
2. **Few dependencies** — Go stdlib + goldmark for markdown, mmdc (optional) for mermaid. No JS frameworks, no build tools, no bundlers
3. **GitHub Flavoured Markdown + Mermaid** — GFM tables, task lists, autolinks, strikethrough. Mermaid diagrams rendered server-side via `mmdc` as base64 PNGs
4. **Neovim-native** — Lua plugin, no Vimscript, uses `vim.system()` for subprocess calls

## Architecture

```
markmaid/
├── AGENTS.md
├── go.mod
├── go.sum
├── cmd/
│   └── markmaid/
│       └── main.go          # CLI: reads stdin markdown, writes HTML to stdout
├── lua/
│   └── markmaid/
│       ├── init.lua          # setup(), config, :Markmaid command
│       └── render.lua        # orchestrates: read buffer → call binary → open browser
├── plugin/
│   └── markmaid.lua          # auto-load: auto-build binary if missing, register command
└── bin/
    └── markmaid              # compiled Go binary (gitignored)
```

## Go CLI (`cmd/markmaid/main.go`)

- Reads markdown from **stdin**, writes self-contained HTML to **stdout**
- Flags: `--theme dark|light`, `--max-width <px>`
- Uses **goldmark** with GFM extension (tables, task lists, autolinks, strikethrough)
- No syntax highlighting — code blocks are styled `<pre><code>` with CSS
- Mermaid handling:
  - Scans for ` ```mermaid ` fenced code blocks
  - Writes each to a temp `.mmd` file
  - Runs `mmdc -i <file> -o <file>.png -b <bg> -t <theme> --scale 3`
  - Base64 encodes the PNG and embeds as `<img src="data:image/png;base64,...">`
  - If `mmdc` is not on PATH, falls back to rendering as `<pre><code class="language-mermaid">`
- Output is a single self-contained HTML file (CSS inlined, no external resources)

## Neovim Plugin

- **Command**: `:Markmaid` — export current buffer to HTML and open in browser
- **Config** via `require('markmaid').setup({})`:
  - `theme` — `nil` (reads `vim.o.background`), `"dark"`, or `"light"`
  - `output_dir` — where HTML files are written (default: `/tmp`)
  - `max_width` — viewport max-width in pixels (default: `1200`)
- **Auto-build**: on plugin load, if `bin/markmaid` doesn't exist, runs `go build`
- **No auto-render**: export is explicit via `:Markmaid` command only

## Design Decisions

- **Go over Node/Python** — single static binary, fast startup, no runtime dependencies
- **mmdc server-side** — avoids client-side canvas/SVG complexity, produces copy-pasteable PNGs
- **No live reload / WebSocket** — keep it simple, re-run `:Markmaid` to regenerate
- **Self-contained HTML** — images are base64 embedded, CSS is inlined, file works offline
- **Symlink for dev** — plugin lives at `~/Programming/markmaid`, symlinked into nvim pack path

## Style

- Lua: 2-space indent, no semicolons
- Go: standard `gofmt`
- Keep files short — each file should have a single clear purpose
