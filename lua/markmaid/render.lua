local M = {}
local config = function() return require("markmaid").config end

-- Resolve the plugin root directory (two levels up from this file)
local function plugin_root()
  local src = debug.getinfo(1, "S").source:gsub("^@", "")
  return vim.fn.fnamemodify(src, ":h:h:h")
end

local function binary_path()
  return plugin_root() .. "/bin/markmaid"
end

function M.build()
  local root = plugin_root()
  local bin = binary_path()
  vim.notify("markmaid: building binary...", vim.log.levels.INFO)
  local result = vim.system(
    { "go", "build", "-o", bin, "./cmd/markmaid" },
    { cwd = root, text = true }
  ):wait()
  if result.code ~= 0 then
    vim.notify("markmaid: build failed: " .. (result.stderr or ""), vim.log.levels.ERROR)
    return false
  end
  vim.notify("markmaid: build complete", vim.log.levels.INFO)
  return true
end

function M.ensure_binary()
  local bin = binary_path()
  if vim.fn.filereadable(bin) == 1 then
    return true
  end
  return M.build()
end

function M.render()
  if not M.ensure_binary() then
    return
  end

  local cfg = config()
  local theme = cfg.theme or vim.o.background or "dark"
  local max_width = tostring(cfg.max_width)
  local bin = binary_path()

  -- Read current buffer
  local lines = vim.api.nvim_buf_get_lines(0, 0, -1, false)
  local markdown = table.concat(lines, "\n")

  -- Determine output path
  local bufname = vim.fn.expand("%:t")
  if bufname == "" then bufname = "untitled.md" end
  local htmlname = bufname:gsub("%.md$", "") .. ".html"
  local outpath = cfg.output_dir .. "/markmaid-" .. htmlname

  -- Run the binary asynchronously
  vim.notify("markmaid: rendering...", vim.log.levels.INFO)
  vim.system(
    { bin, "--theme", theme, "--max-width", max_width },
    { stdin = markdown, text = true },
    function(result)
      vim.schedule(function()
        if result.code ~= 0 then
          vim.notify("markmaid: render failed: " .. (result.stderr or ""), vim.log.levels.ERROR)
          return
        end

        local f = io.open(outpath, "w")
        if not f then
          vim.notify("markmaid: cannot write to " .. outpath, vim.log.levels.ERROR)
          return
        end
        f:write(result.stdout)
        f:close()

        vim.ui.open(outpath)
        vim.notify("markmaid: " .. outpath, vim.log.levels.INFO)
      end)
    end
  )
end

return M
