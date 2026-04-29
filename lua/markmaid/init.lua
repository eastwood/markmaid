local M = {}

M.config = {
  theme = nil,
  output_dir = "/tmp",
  max_width = 1200,
}

function M.setup(opts)
  M.config = vim.tbl_deep_extend("force", M.config, opts or {})
end

return M
