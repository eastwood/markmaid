# Markmaid

A minimal Neovim plugin that exports markdown to self-contained HTML and opens it in your browser. Supports GitHub Flavoured Markdown and Mermaid diagrams rendered as embedded PNGs.

No live preview, no WebSocket, no bundler. Run `:Markmaid`, get an HTML file, done. Copy and paste support just works.

## Prerequisites

- **Neovim** >= 0.10
- **Go** >= 1.21 (to build the binary — the plugin auto-builds on first load)
- **mmdc** (optional) — for Mermaid diagram rendering. Install via `npm install -g @mermaid-js/mermaid-cli`. Without it, mermaid blocks render as plain code.

## Install

Using Neovim's built-in package manager (`vim.pack.add`):

```lua
vim.pack.add({
  { src = "https://github.com/eastwood/markmaid" },
})
```

On first load, the plugin builds the Go binary automatically. If you prefer to build manually:

```sh
cd ~/.local/share/nvim/site/pack/plugins/start/markmaid
go build -o bin/markmaid ./cmd/markmaid
```

## Setup

```lua
require("markmaid").setup({
  theme = nil,         -- nil = follows vim.o.background, or "dark" / "light"
  output_dir = "/tmp", -- where HTML files are written
  max_width = 1200,    -- viewport max-width in pixels
})
```

All are optional, I've chosen smart defaults.

## Usage

Open any markdown file and run:

```
:Markmaid
```

This reads the current buffer, renders it to a self-contained HTML file, and opens it in your default browser.

Suggested keymap:

```lua
vim.keymap.set('n', '<leader>mp', '<cmd>Markmaid<cr>', { desc = 'Export Markdown to HTML' })
```

## How it works

1. Lua reads the current buffer and pipes it to the `markmaid` Go binary via stdin
2. The Go binary parses markdown with [goldmark](https://github.com/yuin/goldmark) (GFM extension)
3. Mermaid fenced code blocks are extracted, rendered to PNG via `mmdc`, and embedded as base64 `<img>` tags
4. Output is a single HTML file with all CSS inlined — no external resources, works offline
5. The file is written to `output_dir` and opened with your system browser

## Rebuilding

To force a rebuild of the Go binary:

```
:lua require("markmaid.render").build()
```

## License

MIT
