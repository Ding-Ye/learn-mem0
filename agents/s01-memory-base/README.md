# s01 — Memory Base

Smallest slice of mem0: an in-memory `Store` that satisfies the
`MemoryBase` contract from upstream `mem0/memory/base.py`.

No LLM. No embeddings. No SQLite. Just `add / get / get_all / update /
delete / history` plus the audit-log shape that later chapters reuse.

## Run

```bash
cd agents/s01-memory-base
go test -v ./...
go run ./cmd/demo
```

## What it teaches

- The **Record** struct (id / content / user_id / agent_id / run_id /
  metadata / created_at / updated_at) you'll see at every layer of mem0.
- The **Scope** triple `(user_id, agent_id, run_id)` and why wildcards
  matter — same semantics upstream uses for namespacing.
- The **Event** audit log shape that s03 will move into SQLite.
- The deliberate omission: upstream's `Memory.add()` calls an LLM to
  extract facts and dedup; we just store the raw text. That LLM pass
  arrives in s04.
