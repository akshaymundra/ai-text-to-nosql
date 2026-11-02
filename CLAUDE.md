# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repo layout

- `server/`: Go service that turns natural-language requests into DynamoDB queries. Its own `server/CLAUDE.md` holds the commands, architecture and conventions; read it before working there.
- `client/`: React + Vite + Tailwind frontend for registering a workspace, managing schemas and running queries against the API. Its own `client/CLAUDE.md` holds the commands, structure and conventions (theme tokens, constants); read it before working there.
- Repo-level Claude setup lives in `.claude/` (graph skills, hooks) and `.mcp.json` (code-review-graph server). Service-specific skills live in `server/.claude/skills/`.

## Database changes: never by Claude

- Claude never runs migrations (`make migrate-up`, `make migrate-down`, `goose up`, `down`, `redo`, `reset` or any other state-changing goose command) and never changes a database directly (no DDL or DML through `psql`, `docker exec`, scripts or app code).
- Claude may write migration files (`make migrate-create`) and run read-only commands (`make migrate-status`, `goose validate`, `SELECT`); Akshay reviews and runs migrations.
- Enforced by the `PreToolUse` hook `.claude/hooks/block-db-changes.sh`. Do not work around it.

## MCP Tools: code-review-graph

**IMPORTANT: This project has a knowledge graph. ALWAYS use the
code-review-graph MCP tools BEFORE using Grep/Glob/Read to explore
the codebase.** The graph is faster, cheaper (fewer tokens), and gives
you structural context (callers, dependents, test coverage) that file
scanning cannot.

### When to use graph tools FIRST

- **Exploring code**: `semantic_search_nodes` or `query_graph` instead of Grep
- **Understanding impact**: `get_impact_radius` instead of manually tracing imports
- **Code review**: `detect_changes` + `get_review_context` instead of reading entire files
- **Finding relationships**: `query_graph` with callers_of/callees_of/imports_of/tests_for
- **Architecture questions**: `get_architecture_overview` + `list_communities`

Fall back to Grep/Glob/Read **only** when the graph doesn't cover what you need.

### Key Tools

| Tool | Use when |
| ------ | ---------- |
| `detect_changes` | Reviewing code changes — gives risk-scored analysis |
| `get_review_context` | Need source snippets for review — token-efficient |
| `get_impact_radius` | Understanding blast radius of a change |
| `get_affected_flows` | Finding which execution paths are impacted |
| `query_graph` | Tracing callers, callees, imports, tests, dependencies |
| `semantic_search_nodes` | Finding functions/classes by name or keyword |
| `get_architecture_overview` | Understanding high-level codebase structure |
| `refactor_tool` | Planning renames, finding dead code |

### Workflow

1. The graph auto-updates on file changes (via hooks).
2. Use `detect_changes` for code review.
3. Use `get_affected_flows` to understand impact.
4. Use `query_graph` pattern="tests_for" to check coverage.
