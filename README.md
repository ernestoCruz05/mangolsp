# mangolsp

Language server for [mango](https://github.com/mangowm/mango) (mangowm) config files.
Completion, diagnostics, and hover for `~/.config/mango/config.conf`.

The option database is generated from mango's source: `go run ./gen -mango <mango checkout>`.

## Install

```sh
go install github.com/ernestoCruz05/mangolsp/cmd/mangolsp@latest
```

## Neovim

```lua
vim.filetype.add({
  pattern = {
    ['.*/%.config/mango/.*%.conf'] = 'mango',
    ['/etc/mango/.*%.conf'] = 'mango',
  },
})

vim.lsp.config('mangolsp', {
  cmd = { 'mangolsp' },
  filetypes = { 'mango' },
  root_markers = { '.git' },
})
vim.lsp.enable('mangolsp')
```

## Helix

```toml
# languages.toml
[language-server.mangolsp]
command = "mangolsp"

[[language]]
name = "mango"
scope = "source.mango"
file-types = [{ glob = ".config/mango/**/*.conf" }, { glob = "/etc/mango/*.conf" }]
language-servers = ["mangolsp"]
```

## VS Code

The extension in `editors/vscode/` expects `mangolsp` on your `$PATH`.

```sh
cd editors/vscode && npm install && npx vsce package
code --install-extension mangolsp-0.1.0.vsix
```

Disclosure: I had no input on this one. I don't use VS Code and I'm not familiar
with building extensions for it, so I asked an LLM to implement it. Treat it as a
placeholder. If anybody more experienced wants to PR a better one, that would be nice.

## Zed

The extension in `editors/zed/` expects `mangolsp` on your `$PATH`. Zed builds it
from source, so you need Rust with the `wasm32-wasip1` target:

```sh
rustup target add wasm32-wasip1
```

Then run `zed: install dev extension` from the command palette and pick
`editors/zed/`. Zed shells out to `cargo`, so launch it from a terminal if your
desktop session's `$PATH` doesn't have one.

Zed matches languages by file extension rather than by directory, so the
extension does not claim every `.conf` file on your disk. Opt in where your
config lives:

```json
// ~/.config/mango/.zed/settings.json
{ "file_types": { "mango": ["*.conf"] } }
```

Same disclosure as the VS Code extension above.

## What it checks

The server only reports what the option database can actually prove, so it stays
quiet instead of guessing.

It flags option names it doesn't recognise, and suggests a correction when one is
close enough to be a plausible typo. It checks each value against the type the
generator found in mango's source: integers, numbers, hex colors, and float
arrays of a fixed length. Where `db/overlay.toml` supplies an `enumValues` list,
it checks the value is one of them. It also checks the action field of `bind*`
and `gesturebind` lines against mango's real action names.

A number outside a known range is a warning rather than an error, and the message
says mango will clamp it, because that is what mango does with it. When the
generator could not work out an option's type, the server checks the name and
leaves the value alone.

## Updating the option database

```sh
git clone https://github.com/mangowm/mango /tmp/mango
go run ./gen -mango /tmp/mango
# review the options.json diff, then commit
```

The generator refuses to write output that looks broken: fewer than 150 options,
fewer than 50 actions, or an option count more than 10% below the committed
database. A failure there means mango refactored its parser and the extraction
patterns in `gen/extract.go` need updating. Don't bypass the check.

`db/options.json` is generated, so never edit it by hand. Descriptions and
overrides belong in `db/overlay.toml`, which is merged over the generated data.
