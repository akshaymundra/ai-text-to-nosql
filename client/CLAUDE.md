# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in `client/`.

## Project

React frontend for the Go API in `server/`: register or sign in to a workspace, manage table schemas, ask questions in English, and run the resulting DynamoDB queries. All data comes from the API; the client holds no business rules beyond input checks that mirror the server.

Stack: React 19, TypeScript, Vite, Tailwind CSS v4 (configured in CSS, no `tailwind.config.js`), react-router v8 (`createBrowserRouter`), TanStack Query v5, oxlint, Prettier. No other UI, form or icon libraries.

## Commands

```sh
pnpm dev         # Vite on localhost:5173 (listens on [::1]); proxies /api to VITE_API_PROXY_TARGET (default http://127.0.0.1:3001)
pnpm typecheck   # tsc -b
pnpm lint        # oxlint
pnpm format      # prettier --write . (sorts Tailwind classes)
pnpm build       # typecheck + production build to dist/
```

The API must be running (`make run` in `server/`). Copy `.env.sample` to `.env` only to point the proxy at another port.

## Structure

```
src/
├── main.tsx                 Providers + RouterProvider
├── app/                     router.tsx (every route), Providers.tsx, queryClient.ts, NotFoundPage.tsx
├── styles/index.css         Tailwind import and the theme tokens
├── constants/               routes, API endpoints and query keys, codes and labels, validation, defaults, storage keys
├── types/api.ts             DTOs mirroring server/internal/types and server/internal/model
├── lib/                     api-client (fetch wrapper, ApiError), session, storage, format, cn
├── components/ui/           shared presentational components (Button, Field, Card, Alert, DataTable, ...)
├── components/layout/       AppLayout, AuthLayout, ThemeToggle
└── features/<feature>/      auth, schemas, queries, theme: api.ts, hooks.ts, pages, components/
```

## Conventions

- **Constants in one place.** Routes and path builders, endpoints, TanStack query keys, error/rejection/warning codes, validation limits, defaults and storage keys live in `src/constants/`. No such string literals elsewhere.
- **Data flow.** A feature's `api.ts` is the only place it calls `apiRequest`; `hooks.ts` wraps those calls in `useQuery`/`useMutation` with keys from `constants/api.ts`. Components use the hooks, never `fetch`.
- **API client.** `apiRequest` returns the `data` of the `{data}` envelope, or throws `ApiError {status, code, message}` built from `{error}`. A 401 sent with a token signs the user out (handler registered by `AuthProvider`); sign-out clears the query cache.
- **Types follow the server.** When a Go request, response or model changes, update `types/api.ts` (and `constants/codes.ts` for new codes). Rejection and warning codes get short labels only; explanations come from the server's `explanation` field.
- **Theme.** Colors exist only as tokens in `styles/index.css` (`:root` for light, `.dark` for dark), exposed as utilities such as `bg-surface`, `text-fg-muted`, `border-border`, `bg-primary`, `text-danger`, `bg-code-bg`. Never use raw palette classes (`bg-indigo-600`, `text-slate-500`). Status colors are reserved: success = valid, warning = query warnings, danger = rejections, errors and destructive actions. Dark mode is the `.dark` class on `<html>`, set before first paint by the script in `index.html`, which repeats the theme storage key.
- **Shared components.** Reuse `components/ui/` before writing markup; add a component there only when a second feature needs it. Variants live in the component as a typed map (`VARIANTS`, `TONES`).
- **Feature placement.** Code used by one feature stays in `features/<feature>/`. A page is `<Name>Page.tsx` at the feature root; its parts go in `components/`.
- **State.** Server state in TanStack Query only; local UI state in `useState`. Session and theme in localStorage through `lib/storage.ts`, which never throws.
- **Style.** Function components with named exports, props typed inline or as `<Name>Props`, no default exports, `@/` imports across folders and relative imports within a feature. No comments unless they explain a non-obvious why.
- **Tests.** None yet (decided 2026-11-02); verify with `pnpm typecheck`, `pnpm lint`, `pnpm build` and a manual run.
