# gtkcss-lsp

Language server for GTK CSS (`gtk.css`) files.

## Features

- Autocompletion for `@define-color` variables
- Hover support (stub)

## Installation

```bash
go install github.com/NoamNeo/gtkcss-lsp@latest
```

## Usage

Point your LSP client to `~/go/bin/gtkcss-lsp`. Example for Neovim (lspconfig):

```lua
require('lspconfig').gtkcss_lsp.setup{}
```

## Supported GTK CSS

- `@define-color` directive completion

## License

[Choose one]
