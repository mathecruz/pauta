# Pauta

Kanban local para as ideias dos meus projetos (Platformoon, Tallyo, Rente, Tastigo), usado pela tela ou conversando com o Claude.

## Rodar

Requer Go 1.27 e Node 24.

```sh
make run
```

Compila, sobe o servidor e abre `http://localhost:8790` no navegador. Ctrl+C encerra. O binário `bin/pauta` já leva a tela dentro. Os dados ficam em `~/.pauta/pauta.json`; `-data` e `-port` mudam o arquivo e a porta.

| Alvo | O que faz |
|---|---|
| `make run` | Compila, sobe e abre o navegador |
| `make dev` | Servidor em `:8790` e Vite em `:5174` |
| `make build` | Gera `bin/pauta` |
| `make test` | Testes do Go e da tela |

`make dev` usa os mesmos dados de `~/.pauta`.

## Conectar o Claude

Com o Pauta rodando:

```sh
claude mcp add --transport http --scope user pauta http://127.0.0.1:8790/mcp
```

Dentro desta pasta não precisa: o `.mcp.json` já registra o servidor. Depois é só pedir:

- "Anota no Tallyo: ler recibo por foto"
- "O que está em andamento?"
- "Passa a ideia 12 para fazendo"

Ferramentas: `list_ideas`, `list_projects`, `add_ideas`, `update_idea`, `move_idea`, `discard_idea`, `restore_idea`, `add_project`, `remove_project`.

## Teclado

- `N`: nova ideia
- `Alt` + setas, com uma ideia em foco: muda de etapa ou de posição
- `Esc`: fecha o painel

Descartar não apaga: a ideia fica em "Descartadas" e pode ser recuperada.
