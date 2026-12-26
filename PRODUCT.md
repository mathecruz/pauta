# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Go (HTTP server, MCP and local file) + Preact and TypeScript (Vite), embedded in a single binary. Chosen by the user, same as Kingfisher. Runs only on the user's machine.

## Users

A single person who builds and maintains several projects of their own at the same time, mostly on a computer.

## Product Purpose

Pauta gathers the ideas of the Platformoon, Tallyo, Rente and Tastigo projects on one board. It works when no idea gets lost and the person can tell from one screen what is in progress in each project.

## Positioning

One board for all personal projects, fed both from the screen and by talking to Claude over MCP.

## Operating Context

- Ideas come up in the middle of conversations with Claude Code and are noted right there, over MCP; the screen shows the change immediately.
- Open source issues stay in Kingfisher. Pauta is for ideas about the user's own projects.

## Capabilities and Constraints

- Kanban board with four fixed columns, shown as Ideias, A fazer, Fazendo and Feito (`ideas`, `todo`, `doing` and `done` in the code).
- All projects on the same board, with a filter to focus on one.
- Initial projects: Platformoon, Tallyo, Rente and Tastigo. Others can be created.
- Local MCP server to create, look up, change, move, discard and restore ideas.
- Discarding is reversible; ideas are never permanently deleted.
- Data in a local file, with no account or external service. The file never goes to the repository.
- Interface in Brazilian Portuguese; code, README and this document in English.
- Open: the name "Pauta" is provisional, picked by the assistant; what Platformoon and Tastigo are is not documented.

## Brand Commitments

- Dark mode only (user request). There is no light theme.

## Evidence on Hand

There are no real ideas on record. The board starts empty; examples used in tests must not go into the user's data.

## Product Principles

1. Noting an idea takes seconds, on screen or in conversation.
2. An idea's project is recognizable without opening the idea.
3. What is in progress comes before what is stored.
4. The screen and MCP do the same things, under the same rules.
