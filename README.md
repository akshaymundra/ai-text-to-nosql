# AI Text to NoSQL

Ask a question in plain English, get a DynamoDB query that has been checked against your table schemas, or a clear reason why it cannot run.

![Demo at 2x speed: two valid queries and two rejected ones](docs/demo/demo.gif)

[Watch the full demo (MP4, 85 seconds)](docs/demo/demo.mp4)

> **Status: finished as a learning project, not in active development.** It runs locally against DynamoDB Local only. See [Why I stopped](#why-i-stopped).

## The idea

Language models write queries that look right but may use a field that does not exist or read a whole table. Here the model does one small job: turn the sentence into structured data. Plain Go code makes every other decision, including which index to use and whether the query is allowed.

| Request | Outcome |
| --- | --- |
| Show the 2 latest invoices for acme | Valid: queries by organization, newest first, limit 2 |
| Overdue invoices | Valid: uses the status index |
| All active users | Rejected: needs a full table scan, and lists the keys you can query by |
| Find users by phone number 555-1234 | Rejected: `users` has no such field |

## How it works

```mermaid
flowchart LR
    A[Question] --> B[Find matching tables<br/>pgvector]
    B --> C[Extract intent<br/>local LLM]
    C --> D[Validate fields<br/>and operators]
    D --> E[Resolve dates]
    E --> F[Pick key or index]
    F --> G[Compile query]
    G --> H[Explain and save]
    H --> I[Run on DynamoDB<br/>when the user clicks]
    D -. invalid .-> R[Reject with a reason]
    F -. needs a scan .-> R
```

- The model never names an index. The planner picks it from the schema.
- Queries are compiled and saved on the server. The browser sends only a query ID to run one, so it cannot skip the checks.
- Each workspace has its own schemas, and table search is limited to that workspace.

**Stack:** Go (chi, pgx, zap), Postgres with pgvector, DynamoDB Local, Ollama (`qwen3.5` and `qwen3-embedding`), React, TypeScript, Vite, Tailwind CSS.

## Results

Last recorded run, 2026-11-03, with `qwen3.5:4b`:

| Set | Correct rows returned | Exact query match |
| --- | --- | --- |
| Tuning (59 cases) | 58 | 56 |
| Held-out (21 cases) | 21 | 20 |

The cases include requests that must be rejected. I wrote both sets myself over a small demo dataset, so treat the scores as a regression check, not a general benchmark.

## Run it locally

You need Go 1.25+, Node.js with pnpm, Docker and [Ollama](https://ollama.com).

1. Start the databases and pull the models:

   ```sh
   docker run -d --name text-to-nosql-pg -p 5432:5432 \
     -e POSTGRES_USER=user -e POSTGRES_PASSWORD=password -e POSTGRES_DB=text_to_nosql \
     pgvector/pgvector:pg18-trixie
   docker run -d --name text-to-nosql-dynamo -p 8081:8000 amazon/dynamodb-local

   ollama pull qwen3.5:4b
   ollama pull qwen3-embedding:0.6b
   ```

2. Configure and start the API:

   ```sh
   cd server
   cp .env.sample .env
   ```

   In `.env`, set `JWT_SECRET` and `DEMO_WORKSPACE_PASSWORD`, and set `EXTRACTION_MODEL=qwen3.5:4b` (the sample uses the larger `qwen3.5:9b`). Then:

   ```sh
   make migrate-up
   make seed        # drops and recreates the demo tables in DynamoDB Local
   make run         # http://localhost:3001
   ```

3. In a second terminal, register the demo workspace and its schemas:

   ```sh
   cd server
   make register-demo
   ```

4. In a third terminal, start the client:

   ```sh
   cd client
   pnpm install
   pnpm dev         # http://localhost:5173
   ```

Sign in as `demo-local` with the password you set.

### Checks

```sh
cd server
make test           # unit tests and reference cases, no model needed
make eval           # needs Ollama and both databases
make eval-holdout

cd ../client
pnpm lint
pnpm build
```

## Known limits

- Runs queries on DynamoDB Local only. Connecting a real AWS account is not built.
- One table per request. No joins, no aggregates, and sorting only by a table or index sort key.
- Names are not turned into IDs: "acme" works because it is the organization ID in the demo data.
- The API cuts off responses after 15 seconds. If the model is still loading, the first question can fail with a 502. Asking again works.
- Not ready for production: no login rate limit, and CORS allows every origin.

## Why I stopped

Developers are the obvious users, and an AI coding assistant already serves them better: it can read the schema and the code around it, with a much stronger model. An AWS role without `dynamodb:Scan` also blocks full scans on its own.

The approach may still suit people without access to the codebase, or a product where generated queries run with nobody reviewing them. I have not tested either with real users, so I stopped before building AWS support.

What I would reuse:

- Let the model parse, and let ordinary code decide.
- Build the evaluation set before the prompt, and keep some cases you never tune against.
- Score by the rows returned, since different queries can be equally correct.
- Give small models computed facts, such as a calendar, instead of asking them to do date arithmetic.

## Repo layout

- [`server/`](server/): Go API, query pipeline, migrations and evals. Design notes are in [`idea.md`](server/docs/idea.md) and [`erd.md`](server/docs/erd.md).
- [`client/`](client/): React app.
