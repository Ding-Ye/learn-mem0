# s01 · Memory Base

## Problem

"Giving AI memory" sounds mystical, but once you unpack it the shopping
list is short: **how do you store a fact, get it back, and know who last
modified it.**

mem0 writes that minimum surface as the `MemoryBase` abstract class in
[`mem0/memory/base.py`](https://github.com/mem0ai/mem0/blob/main/mem0/memory/base.py) —
five abstract methods (`get / get_all / update / delete / history`)
plus `add`, which doesn't live on the base class but every backend ships.
Everything else in upstream mem0 (LLM fact extraction, vector search,
SQLite audit, graph memory, rerankers) is built around exactly those six
methods.

This first chapter introduces no LLM, no vectors, no persistence. We
only freeze the data contract and the audit contract so the next nine
chapters have something to extend.

## Solution

A `Store` struct with two maps:

- `records map[string]*Record` — live memories
- `history map[string][]Event` — full audit trail (kept even after DELETE)

The API mirrors mem0's Python method signatures one-to-one:

```
            ┌────────────────────────────────────────────┐
            │              s01 Store                     │
add ────────►│  records[id] = Record{...}                 │
get ────────►│  records[id]                               │
get_all ────►│  filter(records, by scope)                 │
update ─────►│  records[id].Content = ...                 │
delete ─────►│  delete(records, id)  // history kept      │
history ────►│  history[id]                               │
            └────────────────────────────────────────────┘
                            │
                            ▼ append on every mutation
            history[id] = [{ADD..}, {UPDATE..}, {DELETE..}]
```

The whole chapter is ~180 lines of Go with one external dependency
(`google/uuid`).

## How It Works

Three design notes worth stating explicitly:

1. **Scope is a `(user_id, agent_id, run_id)` triple**, with any empty
   field acting as a wildcard. This is how mem0 multi-tenants: one
   `Memory` instance serves many users, each user can have many agents,
   and each agent can have many runs (one conversation = one run).
   `GetAll`'s filter is a helper: all non-empty fields must match exactly.

2. **Delete does not erase history.** `records[id]` is removed, but
   `history[id]` survives forever, with a final `{Op: "DELETE", OldValue:
   ...}` event appended. This semantics comes from upstream's SQLite
   `history` table — even when a memory leaves the vector store, the
   audit chain stays intact. s03 swaps the slice for SQLite without
   changing semantics.

3. **Update both mutates `records[id].Content` and appends an Event.**
   This is the "one write, all side effects explicit" pattern you see in
   upstream `_create_memory / _update_memory` too.

## What Changed

Chapter one — no diff, everything is new:

- `agents/s01-memory-base/memory.go` — `Record`, `Event`, `Scope`, `Store`, six methods
- `agents/s01-memory-base/memory_test.go` — seven tests
- `agents/s01-memory-base/cmd/demo/main.go` — a CLI exercising the full lifecycle

## Try It

```bash
cd agents/s01-memory-base
go test -v ./...
go run ./cmd/demo
```

Expected: the demo prints alice's two memories (newest first), then the
full history of the one we updated (ADD + UPDATE events).

## Upstream Source Reading

| Upstream file | What to read | Mapping in this chapter |
|---|---|---|
| [`mem0/memory/base.py:1-63`](https://github.com/mem0ai/mem0/blob/main/mem0/memory/base.py) | `MemoryBase`'s 5 abstract methods | `Store`'s `Get / GetAll / Update / Delete / History` |
| [`mem0/memory/main.py:add`](https://github.com/mem0ai/mem0/blob/main/mem0/memory/main.py) | The full `Memory.add` (LLM facts + vector search + ADD/UPDATE/DELETE decisions) | `Store.Add`'s "naked" counterpart |
| [`mem0/memory/storage.py`](https://github.com/mem0ai/mem0/blob/main/mem0/memory/storage.py) | Upstream's SQLite history schema | s01 uses an in-memory slice; s03 swaps it |
| [`upstream-readings/s01-base-contract.py`](../../upstream-readings/s01-base-contract.py) | Annotated excerpt of upstream base.py | Recommended companion read |

After reading you should be able to answer: why does upstream's
`MemoryBase` deliberately **not** include `add`? (Hint: because the
implementation diverges wildly — the hosted client POSTs the raw
messages to a platform API, while the OSS Memory needs a local LLM to
extract facts. The signatures match but the behaviour is dialect-specific.
The base class only constrains the *read side*; writes belong to each
backend.)

## Next chapter preview

s02 adds **embeddings**: each Record gets a vector, plus a
`search(query) -> []Record` method backed by plain cosine similarity.
s03 will then explain why naive cosine breaks at 100K memories — and
what mem0's multi-signal retrieval does instead.
