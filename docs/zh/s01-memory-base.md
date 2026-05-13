# s01 · Memory Base

## Problem

「给 AI 加记忆」听起来玄学，但拆开看其实只有一个清单：**怎么存一条事实，怎么把它取回来，怎么知道这条事实最近一次是谁改的。**

mem0 把这个最小接口写在 [`mem0/memory/base.py`](https://github.com/mem0ai/mem0/blob/main/mem0/memory/base.py) 里——`get / get_all / update / delete / history` 五个抽象方法，再加上一个不在抽象基类、但每个实现都必须有的 `add`。整个上游 mem0 的所有花里胡哨（LLM 抽事实、向量检索、SQLite 审计、图记忆、reranker），全是围绕这 6 个方法堆砌的。

第一章不引入 LLM，不引入向量，也不引入持久化。我们只把数据契约和审计契约确定下来，让后面 9 章的扩展都有锚点。

## Solution

写一个 `Store` struct，内部是两个 map：
- `records map[string]*Record` —— 当前活着的记忆
- `history map[string][]Event` —— 每条记忆的修改历史（包括 DELETE 之后仍然保留）

API 严格对齐 mem0 Python 端的方法签名：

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
                            ▼ append per mutation
            history[id] = [{ADD..}, {UPDATE..}, {DELETE..}]
```

整章 ~180 行 Go，没有外部依赖（uuid 一个除外）。

## How It Works

三个值得说明的设计点：

1. **Scope 是 (user_id, agent_id, run_id) 三元组**，任何字段为空 = 通配符。这是 mem0 在多租户场景的核心抽象：同一个 `Memory` 实例可以服务多个用户、多个 agent，同一个 agent 又可以分 run（一次对话 = 一个 run）。`GetAll` 的 filter 实现就一个 helper 函数：所有非空字段必须严格匹配。

2. **Delete 不真删历史**。`records` 里 `delete(id)`，但 `history[id]` 永久保留，并加上一条 `{Op: "DELETE", OldValue: ...}`。这个语义来自上游 SQLite 的 `history` 表 —— 即使记忆从向量库里下线了，审计链不会断。s03 把 `history` 真换成 SQLite 时只是换存储后端，语义不变。

3. **Update 既改 `records[id].Content`，又 append 一条 Event**。这是「写一份事实，所有副作用都明确记录」的范式。如果你看上游 `Memory._create_memory / _update_memory` 等函数，会发现它们也是这个 pattern。

## What Changed

第一章无 diff，全部新增：

- `agents/s01-memory-base/memory.go` —— `Record`、`Event`、`Scope`、`Store`、6 个方法
- `agents/s01-memory-base/memory_test.go` —— 7 个测试（add/get/scope filter/update history/delete history/missing 错误/排序）
- `agents/s01-memory-base/cmd/demo/main.go` —— 一个跑通 add/list/update/history 全流程的 CLI

## Try It

```bash
cd agents/s01-memory-base
go test -v ./...
go run ./cmd/demo
```

预期：demo 会列出 alice 的两条记忆（按 created_at 倒序），然后打出 update 之后那条的完整 history（ADD + UPDATE 两条 Event）。

## Upstream Source Reading

| 上游文件 | 你应该读什么 | 在 Go 这里的对应 |
|---|---|---|
| [`mem0/memory/base.py:1-63`](https://github.com/mem0ai/mem0/blob/main/mem0/memory/base.py) | `MemoryBase` 抽象基类的 5 个抽象方法 | `Store` 的 `Get / GetAll / Update / Delete / History` |
| [`mem0/memory/main.py:add`](https://github.com/mem0ai/mem0/blob/main/mem0/memory/main.py) | `Memory.add` 的完整实现（LLM 抽事实、向量检索、ADD/UPDATE/DELETE 决策） | `Store.Add` 的「裸版」对照 |
| [`mem0/memory/storage.py`](https://github.com/mem0ai/mem0/blob/main/mem0/memory/storage.py) | 上游的 SQLite history schema | s01 暂时用 in-memory slice，s03 改 SQLite |
| [`upstream-readings/s01-base-contract.py`](../../upstream-readings/s01-base-contract.py) | 节选 + 注解的上游 base.py | 推荐对照阅读 |

读完后你应该能回答：上游 `MemoryBase` 抽象基类里**为什么没有 `add`**？（提示：因为 add 的实现差异巨大——hosted client 把整段 messages POST 到 platform API，OSS 端要本地跑 LLM；签名一致但行为完全不同。基类只约束「读侧」语义，写侧是各 backend 自己的事。）

## 下一章预告

s02 引入 **embeddings**：给每条 Record 配一个向量，加一个 `search(query) -> []Record` 方法。先用最朴素的 cosine similarity，下一节再讲为啥这个方案在 10 万条记忆时会爆。
