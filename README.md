# learn-mem0

> 渐进式 Go 实现版的 [mem0ai/mem0](https://github.com/mem0ai/mem0) —— 一个给
> AI agent 加「持久个性化记忆」的框架。原版是 Python (67K LOC)，本仓库挑出
> 真正影响 agent 行为的核心 10 个机制，用 Go 一节一节重建出来。
>
> Progressive Go port of mem0, written as a chapter-by-chapter learning
> companion: 10 chapters from the bare MemoryBase contract to an HTTP
> memory server with multi-signal retrieval.

---

## 这是什么 / What this is

[mem0](https://github.com/mem0ai/mem0) 把「LLM 记忆」从论文级别拉到生产级别。
agent 调一行 `memory.add(messages, user_id=...)`，背后发生的事：
LLM 抽事实 → 向量检索类似已有记忆 → LLM 决策 ADD/UPDATE/DELETE/NOOP →
SQLite 写审计日志。

这个仓库不是 mem0 的 fork，也不是生产代码。它是教学副本：

- 用 Go 重写（上游是 Python，67K LOC + 30 个 vector store + 24 个 LLM 后端）
- 每节只挑一条主轴上的概念，60-300 行实现，配测试
- 每节附 ASCII 图、与上一节的 diff、上游源码精选 + 中文注释
- 章节之间独立 module，不共享代码，便于挑章节单独看

适合谁：
- 在写自己的 agent，想理解「记忆层」到底要做哪些 step 才能不退化
- 听过 mem0 但被 67K LOC 吓退
- 想看 retrieval 的多信号融合（embedding + BM25 + entity link）怎么落地

---

## 上手 / Quick start

```bash
git clone https://github.com/Ding-Ye/learn-mem0
cd learn-mem0
cd agents/s01-memory-base
go test ./...
go run ./cmd/demo
```

要求：Go 1.22+，外部依赖只有 `google/uuid`。

---

## 章节地图 / Curriculum

| # | 标题 | 教什么 | 状态 |
|---|---|---|---|
| s01 | memory-base | `MemoryBase` 五个抽象方法 + `Record/Event/Scope` 数据契约 | ✅ |
| s02 | embeddings-cosine | 给每条 Record 加向量；最朴素 cosine search | ⏳ |
| s03 | sqlite-history | 把 in-memory `history[id]` 换成 SQLite，对齐上游 storage.py | ⏳ |
| s04 | fact-extraction-llm | 跑一次 LLM prompt 把对话压成 facts；引入 prompts 抽象 | ⏳ |
| s05 | add-update-decide | 上游核心：拿 facts + 已有相似记忆，让 LLM 决定 ADD/UPDATE/DELETE | ⏳ |
| s06 | vector-store-pluggable | `VectorStore` 接口；in-memory + pgvector 两种实现 | ⏳ |
| s07 | multi-signal-retrieval | embedding + BM25 + entity link 三路融合（April 2026 新算法） | ⏳ |
| s08 | namespace-isolation | `(user_id, agent_id, run_id)` 三元组的完整 filter 路径 + delete_all | ⏳ |
| s09 | http-server | FastAPI → net/http；REST 暴露所有 6 个方法 + auth | ⏳ |
| s10 | async-and-batch | 并发安全 + 批量 add；上游 `AsyncMemory` 的对应版 | ⏳ |
| s_full | integration | 一个最小 chatbot demo 把 s01-s10 接起来 | ⏳ |
| Appendix A | platform-vs-oss | hosted MemoryClient vs OSS Memory 的设计取舍 | ⏳ |
| Appendix B | upstream-map | 完整源码地图 | ⏳ |

每一节是独立 commit；s01 已在 main 上可跑，其余在后续 commit。

---

## 仓库结构 / Layout

```
learn-mem0/
├── agents/
│   └── s01-memory-base/        # 一节 = 一个独立 go module
│       ├── memory.go           # ~180 行核心
│       ├── memory_test.go
│       ├── cmd/demo/main.go
│       ├── README.md
│       └── go.mod
├── docs/
│   ├── zh/s01-memory-base.md
│   └── en/s01-memory-base.md
├── upstream-readings/
│   └── s01-base-contract.py    # 节选 + 注解上游
├── web/                        # （placeholder）
├── .github/workflows/go.yml
├── go.work
├── LICENSE
└── README.md
```

---

## 与上游的关系 / Upstream

- 上游：[mem0ai/mem0](https://github.com/mem0ai/mem0) commit
  `70bc9e51d57fe005d02b7b6d81b56476bade3cb3`（学习版定格在此 sha）。
- 语言：上游 Python，本仓库 Go。教学路径而非 1:1 翻译。
- License：上游 Apache 2.0，本仓库 Apache 2.0。

如果你从上游来想找具体文件的 Go 对应物，看 `docs/zh/sNN-*.md` 的
"Upstream Source Reading" 表。

---

## 致谢 / Credits

致谢 [mem0ai](https://github.com/mem0ai) 团队。mem0 把 agent memory 这件
玄学的事做成可衡量的工程（LoCoMo / LongMemEval 上数十个点的真实提升），
这个 learn 仓库只是把它的精华路径用 Go 复刻一遍，方便学习。
