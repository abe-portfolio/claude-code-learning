# ① オーケストレーター型（Orchestrator-Workers）

```
            ┌─> Worker A ─┐
Planner ────┼─> Worker B ─┼──> Synthesizer ──> 最終回答
            └─> Worker C ─┘
```

## 仕組み

1. **Planner（親）** がタスクを独立したサブタスクに分解します。出力は JSON Schema で `{subtasks: [{role, instruction}]}` に固定しているので、コード側で安全にループできます。
2. **Worker（子）** を `errgroup` で**並列**実行します。各 Worker は別々の API 呼び出し＝**独立したコンテキスト**なので、互いの出力に引きずられません。
3. **Synthesizer（親）** が全 Worker の結果を受け取り、重複を除いて統合します。

## ポイント

- **何本に分けるかを LLM に決めさせる**のがパイプライン型との違いです（動的な分解）。ただし暴走防止に上限（`-workers`）をコードで強制しています。
- 並列化で**待ち時間は短く**なりますが、**トークン消費は増えます**（Worker ごとにタスク全文を渡すため）。
- Claude Code のサブエージェント（Agent ツール）や、Managed Agents のマルチエージェント機能も、考え方はこの型です。

## 実行

```bash
go run ./cmd/orchestrator
go run ./cmd/orchestrator -task "新卒向けの Go 研修カリキュラムを作りたい" -workers 4
```
