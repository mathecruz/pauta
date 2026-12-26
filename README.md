<img src="web/public/favicon.svg" alt="Pauta logo" width="96" height="96">

# Pauta

A local kanban for the ideas of my own projects (Platformoon, Tallyo, Rente, Tastigo), used from the web page or by talking to Claude. The interface is in Brazilian Portuguese.

## Running

Requires Go 1.27 and Node 24.

```sh
make run
```

It builds, starts the server and opens `http://localhost:8790` in the browser. Ctrl+C stops it. The `bin/pauta` binary has the web page inside.

| Target | What it does |
|---|---|
| `make run` | Builds, starts and opens the browser |
| `make dev` | Server on `:8790` and Vite on `:5174` |
| `make build` | Builds `bin/pauta` |
| `make test` | Go and web tests |

Your ideas live in `~/.pauta/pauta.json`, outside the repository. `make dev` and `make run` share that file and port 8790, so run one at a time. The binary accepts `-data` and `-port` to change them.

## Connecting Claude

With Pauta running:

```sh
claude mcp add --transport http --scope user pauta http://127.0.0.1:8790/mcp
```

Inside this folder that is not needed: `.mcp.json` already registers the server. Then just ask:

- "Add to Tallyo: read receipts from a photo"
- "What is in progress?"
- "Move idea 12 to doing"

Tools: `list_ideas`, `list_projects`, `add_ideas`, `update_idea`, `move_idea`, `discard_idea`, `restore_idea`, `add_project`, `remove_project`.

The stages are `ideas`, `todo`, `doing` and `done`, shown as Ideias, A fazer, Fazendo and Feito.

## Keyboard

- `N`: new idea
- `Alt` + arrows, with an idea focused: changes its stage or position
- `Esc`: closes the panel

Discarding does not delete: the idea stays under "Descartadas" and can be restored.

## License

[MIT](LICENSE). The bundled fonts, [Hanken Grotesk](web/public/fonts/hanken-grotesk-OFL.txt) and [JetBrains Mono](web/public/fonts/jetbrains-mono-OFL.txt), are under the SIL Open Font License 1.1.
