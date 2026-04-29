# Markmaid Test Document

## Tables

| Feature        | Status | Priority |
|----------------|--------|----------|
| GFM Tables     | ✅ Done | High     |
| Task Lists     | ✅ Done | High     |
| Mermaid        | ✅ Done | Medium   |
| Autolinks      | ✅ Done | Low      |
| Strikethrough  | ✅ Done | Low      |

| Left | Center | Right |
|:-----|:------:|------:|
| 1    | 2      | 3     |
| foo  | bar    | baz   |
| long content here | centered | 99.99 |

## Task Lists

- [x] Set up Go CLI
- [x] Integrate goldmark with GFM
- [x] Mermaid rendering via mmdc
- [ ] Add more themes
- [ ] Write tests
  - [x] Unit tests for HTML output
  - [ ] Integration tests for mermaid
  - [ ] Edge case: empty document

## Mermaid Diagrams

### Flowchart

```mermaid
flowchart TD
    A[Start] --> B{Is mmdc installed?}
    B -->|Yes| C[Render to PNG]
    B -->|No| D[Fallback to code block]
    C --> E[Base64 encode]
    E --> F[Embed in HTML]
    D --> F
    F --> G[Output HTML]
```

### Sequence Diagram

```mermaid
sequenceDiagram
    participant User
    participant Neovim
    participant Markmaid
    participant Browser

    User->>Neovim: :Markmaid
    Neovim->>Markmaid: stdin (markdown)
    Markmaid->>Markmaid: Parse & render
    Markmaid->>Neovim: stdout (HTML)
    Neovim->>Browser: Open HTML file
```

### Class Diagram

```mermaid
classDiagram
    class Renderer {
        +theme string
        +maxWidth int
        +Render(md []byte) []byte
    }
    class MermaidProcessor {
        +hasMmdc bool
        +Process(code string) string
    }
    Renderer --> MermaidProcessor
```

### Pie Chart

```mermaid
pie title Time Spent on Markmaid
    "Go CLI" : 40
    "Lua Plugin" : 25
    "CSS Styling" : 20
    "Mermaid Support" : 15
```

## Text Formatting

This is **bold**, this is *italic*, and this is ~~strikethrough~~.

Here is some `inline code` and an autolink: https://github.com

> This is a blockquote with **formatting** inside it.
> It can span multiple lines.

## Code Blocks

```go
func main() {
    md, _ := io.ReadAll(os.Stdin)
    html := render(md)
    fmt.Print(html)
}
```

```lua
local M = {}

function M.setup(opts)
  M.config = vim.tbl_deep_extend("force", defaults, opts or {})
end

return M
```

## Nested Lists

1. First item
   - Sub-bullet A
   - Sub-bullet B
2. Second item
   1. Numbered sub-item
   2. Another one
3. Third item

---

*End of test document.*
