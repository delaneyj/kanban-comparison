# Kanban Board – Datastar (Go) Implementation

A Go + Templ + Datastar port of the shared Kanban application used in this repo. The app renders server-driven pages with Datastar handling lightweight signal updates.

## Tech Stack

- **Language**: Go 1.24+
- **Templating**: [Templ](https://templ.guide/)
- **Realtime UI**: [Datastar](https://data-star.dev)
- **Styling**: Tailwind CSS + DaisyUI
- **Data**: SQLite database managed by [`toolbelt`](https://github.com/delaneyj/toolbelt) with embedded SQL migrations and [`sqlc`](https://sqlc.dev/) generated query helpers
