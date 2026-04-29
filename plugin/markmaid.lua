-- Auto-build binary if missing, register :Markmaid command
local render = require("markmaid.render")

-- Build binary on first load if missing
vim.defer_fn(function()
  render.ensure_binary()
end, 0)

-- Register command
vim.api.nvim_create_user_command("Markmaid", function()
  render.render()
end, { desc = "Export current markdown buffer to HTML and open in browser" })
