---
name: eval-harness
description: How to add, run and interpret evaluation cases that score the text-to-DynamoDB pipeline end to end (Ollama extraction, planner, validator, compiler). Use when adding an eval case, fixing a bug found in a query, changing the extraction prompt, the Ollama model or the structured-output schema, or reporting accuracy.
---

# Eval harness

The eval set is the only proof that the LLM stage works. Unit tests cover the deterministic code; evals cover "English in, correct `QueryInput` or correct rejection out".

## Layout and format

Go package `server/evals/` (`evals.go`: `Case`, `Outcome`, `LoadCases`, `OutcomeOf`). One JSON file per case in `server/evals/cases/`, named `<nnn>-<slug>.json`; unknown keys fail loading, so a typo cannot pass silently.

```json
{
  "id": "001-active-acme-users-last-month",
  "request": "Get active users from acme who signed up last month",
  "now": "2026-10-07T12:00:00Z",
  "tags": ["gsi", "filter", "relative-date"],
  "ir": {
    "entity": "users",
    "conditions": [
      {"field": "organization_id", "operator": "eq", "value": "acme"},
      {"field": "created_at", "operator": "between", "value": ["2026-09-01", "2026-09-30"]},
      {"field": "status", "operator": "eq", "value": "active"}
    ]
  },
  "expect": {
    "status": "valid",
    "table": "users",
    "index": "organization-created-at-index",
    "query": {
      "KeyConditionExpression": "#n0 = :v0 AND #n1 BETWEEN :v1 AND :v2",
      "FilterExpression": "(#n2 = :v3)",
      "ExpressionAttributeNames": {"#n0": "organization_id", "#n1": "created_at", "#n2": "status"},
      "ExpressionAttributeValues": {":v0": "acme", ":v1": "2026-09-01T00:00:00Z", ":v2": "2026-09-30T23:59:59Z", ":v3": "active"}
    }
  }
}
```

A rejection case (`field` only when the rejection names one; `SCAN_REQUIRED` does not):

```json
"expect": {"status": "rejected", "code": "INVALID_KEY_CONDITION", "field": "project_id"}
```

Rules:
- `ir` is the reference IR: what a correct extraction produces, with relative dates resolved against `now` and dates left as written (`"2026-09-01"`; the `dates` stage widens them). For a rejection case it is the honest IR of the request, which the pipeline then rejects. Never write an IR that only a wrong extraction would produce.
- A request naming a field no table has ("users by phone number") lists it in `"unmapped_terms": ["phone number"]` next to `ir`; `BuildQuery` turns each term into `UNKNOWN_FIELD` with that term as `field`. Suggestions (`"did you mean name?"`) depend on embeddings, so `expect` never includes them.
- So no case expects `UNKNOWN_TABLE` (extraction enums make it impossible) or `MULTIPLE_KEY_CONDITIONS` (the honest IR for a range is one `between`); unit tests cover those codes.
- `expect` is written by hand from the planner and compiler rules, never copied from pipeline output, or the case proves nothing.
- `ExpressionAttributeValues` are plain JSON values; `OutcomeOf` converts the compiled `{"S": ...}` / `{"N": ...}` before comparing. Filters are each parenthesised. Comparison is exact and relies on deterministic placeholder naming. `ScanIndexForward` is compared (written `"ScanIndexForward": false` for a descending sort; ascending is DynamoDB's default and is left out). `Limit` and warnings are not compared: the rows score checks the item count.
- A request that asks for an order or a count has `"sort": {"field": "created_at", "direction": "desc"}` and/or `"limit": 5` in `ir` ("latest", "newest" and "most recent" are `desc`; "oldest" and "first" are `asc`; a singular "the latest invoice" is limit 1; a plural with no number has no limit). The sort field is not also a condition.
- Only the first rejection is compared (`code`, and `field` when present).
- Rejection `code` must exist in `internal/constants`. Do not invent codes in a case.
- `now` is fixed per case (all current cases use `2026-10-07T12:00:00Z`). Relative dates resolve against it, never the wall clock.
- Values come from `server/schemas-local/` data, so a valid case also returns rows when executed against DynamoDB Local.
- Tags name what a case exercises (`gsi`, `table`, `sort-key`, `filter`, `date-range`, `relative-date`, `tie-break`, `reject`, `scan`, ...), so scores can be reported per feature. Reuse existing tags before adding new ones.
- Current set: `001`-`030` valid, `031`-`046` rejected, `047`-`052` valid with sort or limit, `053`-`056` rejected with sort or limit (`SORT_NOT_SUPPORTED`, `SCAN_REQUIRED`, `INVALID_LIMIT`), `057`-`059` valid date-range cases moved in from the held-out set (they keep their own `now`, 2026-10-14T09:30:00Z). Case `045` ("Acme projects due this month") is deliberately ambiguous: its reference is the tasks reading, which is a scan, so a model that answers with the projects reading fails it.

## Held-out set (`server/evals/holdout/`)

- Same format, ids `h<nn>-<slug>`, a different `now` (`2026-10-14T09:30:00Z`) and wording written without looking at prompt failures. `TestCases` checks its `expect` blocks like the tuning set.
- **Never tune against it.** Read its failures only to report them. A prompt, schema or model change made because of a held-out failure burns that case: move it to `evals/cases/` (renumbered) and write a fresh held-out case in its place, saying so to the user.
- Score it once per prompt version or model, after tuning on `evals/cases/` is done: `make eval-holdout`. The gap between the two scores is the overfitting signal. Target 30 to 50 cases; grow it when a bug or a new feature needs one.

## Running

```sh
make test                       # includes go test ./evals: reference IR -> BuildQuery -> compare with expect, no LLM
go test -run TestCases -v ./evals   # per-case PASS/FAIL
make eval                       # request -> retrieval -> Ollama extraction -> BuildQuery -> run on DynamoDB Local -> score
make eval-holdout               # same over evals/holdout
```

- `TestCases` proves every `expect` against the real schemas before any LLM is involved. A failure there is a wrong case or a pipeline regression, never the model.
- `make eval` needs DynamoDB Local running and seeded (`make seed`). It scores each case twice:
  - **rows** (main score): the reference IR is built with `BuildQuery` and both queries run on DynamoDB Local (read only, every page, or the first `limit` items when the request asked for a count). A valid case passes when both return the same rows, in any order unless the reference IR has a `sort`, which makes the order count; a rejected case passes on the same rejection code. A valid case whose reference returns no rows falls back to exact, and the summary counts those.
  - **exact**: the extracted outcome equals `expect`.
- Rows can pass by coincidence of seed data (4b's h01 reads `due_date` for "billed" and still returns the reference rows), so read both numbers and the cases where they differ.
- It also diffs the extracted IR against `ir`: wrong IR = extraction (prompt/model); right IR but wrong query = planner/compiler bug, which needs a unit test too. It prints one line per case, both scores and both scores per tag.
- Ollama settings are part of the result: pinned model tag, `temperature: 0`, fixed `seed`. Structured output via the `format` JSON schema works with **local Ollama only**; Ollama Cloud does not support it, so cloud runs score extraction without schema enforcement.

## Workflow rules

1. **Bug in a query = eval case first.** Reproduce it as a failing case, then fix.
2. **Any change to the extraction prompt, `format` schema, model or Ollama options:** run `make eval` before and after, and report both scores and which cases flipped. A change that fixes one case and breaks two is a regression.
3. **Never edit an `expect` block to make a case pass** unless the user agrees the expectation was wrong. Say which case and why.
4. Keep cases independent; no case relies on another's output.
5. Do not tune the prompt with the exact wording of eval requests. Add new phrasings as new cases instead, so the set measures generalisation rather than memorisation.
