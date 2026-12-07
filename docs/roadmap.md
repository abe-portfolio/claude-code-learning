# Claude Code 業務活用ロードマップ（メルカリ採用水準を目標に）

作成日: 2026-12-07 / 対象: このプロジェクト「Claude Git（mercari）」の全生成物

---

## 結論

- **ゴール**は「Claude Code を業務レベルで使いこなし、その証拠を GitHub のリポジトリとして見せられる状態」にすることです。最終成果物は **Go 製の自作 MCP サーバー**です。
- 進め方は **5 フェーズ**です。最初に **Git 管理と GitHub 公開の土台（Phase 0）** を作り、以降のすべての成果物をそのリポジトリに積み上げます。
- ここまでに完了しているのは **マルチエージェント 3 パターンの Go サンプル（ビルド・静的検証まで）** だけです。API 実行・GCP デプロイ・ガイド類・MCP サーバーは未着手です。
- 次の一手は **「リポジトリ名と公開範囲（public / private）を決める」** ことです。決まり次第、Phase 0 のタスクから着手できます。

---

## Step 1: ここまでのまとめ

### 1-1. 目的と前提

| 項目 | 内容 |
|---|---|
| 目的 | メルカリが採用する水準で Claude Code を業務に使いこなす |
| 学びたいこと | CLAUDE.md / Skills / プラグインの使い分け、Skills の GitHub 管理、自作 MCP サーバー |
| MCP サーバーのきっかけ | 公式 MCP サーバーが無いサービスや社内ツール向けに、メルカリのエンジニアが自作していると聞いたため |
| 技術スタック | Go、GCP、Terraform |
| MCP サーバーの言語 | Go（公式 `modelcontextprotocol/go-sdk`、または `mark3labs/mcp-go`） |
| 新しい要望 | このプロジェクトの生成物を Git で管理し、GitHub リポジトリに公開したい（GitHub: `abe-portfolio`） |

### 1-2. これまでに説明した内容

**CLAUDE.md の置き場所**

| 場所 | 効く範囲 | Git 管理 |
|---|---|---|
| `~/.claude/CLAUDE.md` | 自分の全プロジェクト | しない（個人設定） |
| `<repo>/CLAUDE.md` または `<repo>/.claude/CLAUDE.md` | そのリポジトリ | **する**（チームで共有） |
| `<repo>/CLAUDE.local.md` | そのリポジトリの自分だけ | しない（`.gitignore` に入れる） |

**マルチエージェントの 3 つの配線パターン（ループエンジニアリング）**

| パターン | 一言でいうと | 向いている場面 |
|---|---|---|
| ① オーケストレーター型 | 親が分解 → 子が並列処理 → 親が統合 | 観点が独立した調査・レビュー |
| ② パイプライン型 | A の出力 → B の入力 → C の入力（直列） | 手順が決まった変換・加工 |
| ③ 評価ループ型 | 生成 ⇄ 評価を合格まで繰り返す | 品質基準が明確な生成物 |

### 1-3. 生成物の現状

| 生成物 | 場所 | 状態 |
|---|---|---|
| マルチエージェント 3 パターン（Go） | `multi-agent-samples/cmd/{orchestrator,pipeline,evalloop}` | `go build` / `go vet` は通過。**Claude API での実行は未実施**（API キー未設定のため） |
| 共通 LLM 呼び出し | `multi-agent-samples/internal/llm/llm.go` | Structured Outputs と server-side fallback を使用 |
| GCP 用 Terraform | `multi-agent-samples/terraform/` | Cloud Run Job ×3、Secret Manager、Artifact Registry。`terraform validate` は通過。**apply は未実施** |
| Docker / Cloud Build | `Dockerfile`, `cloudbuild.yaml` | 未実行 |
| このロードマップ | `docs/roadmap.md` | 本ファイル |

**未着手（計画済み）**: CLAUDE.md / Skills / プラグインの使い分けガイド、Skills の GitHub 管理ガイドとテンプレート、Go 製 MCP サーバーのチュートリアル。

---

## Step 2: リポジトリの構成案

生成物は 1 つのリポジトリ（モノレポ）にまとめる想定です。学習の流れが 1 か所で追え、ポートフォリオとしても見せやすいためです。

```
claude-code-learning/           # github.com/abe-portfolio/claude-code-learning（public）
├── README.md                   # 全体の目次と学習ログへのリンク
├── CLAUDE.md                   # このリポジトリ自体のルール（Phase 1 で作成）
├── .claude/
│   ├── skills/                 # 自作 Skills（Phase 2）
│   └── settings.json           # 権限・フックなどチーム共有設定
├── .github/workflows/          # CI（go build / vet / test, terraform fmt / validate）
├── docs/
│   ├── roadmap.md              # 本ファイル
│   ├── claude-md-skills-plugins.md
│   └── skills-on-github.md
├── multi-agent-samples/        # 既存（Phase 3 で実行・デプロイ）
├── mcp-server/                 # Go 製 MCP サーバー（Phase 4）
└── plugins/                    # 自作プラグイン / マーケットプレイス（Phase 2 後半）
```

---

## Step 3: フェーズ別ロードマップ

| Phase | テーマ | 到達状態 | 目安 |
|---|---|---|---|
| **0** | Git / GitHub の土台 | 既存の生成物が GitHub に公開され、CI が緑 | 0.5〜1 日 |
| **1** | CLAUDE.md を使いこなす | リポジトリ用 CLAUDE.md があり、Claude Code の挙動が意図どおりに変わる | 1 日 |
| **2** | Skills とプラグイン | 自作 Skill を GitHub で管理し、プラグインとして配布できる | 2〜3 日 |
| **3** | マルチエージェントを動かす | 3 パターンを実際に API で実行し、GCP にデプロイできる | 2〜3 日 |
| **4** | Go で MCP サーバーを作る | 自作 MCP サーバーを Claude Code から呼べ、テストと CI がある | 3〜5 日 |
| **5** | 業務水準への仕上げ | セキュリティ・運用・チーム展開の観点で説明できる | 継続 |

目安は 1 日 2〜3 時間で進めた場合の推測です。確証はありません。

---

## Step 4: タスク一覧（何を作り、何を学ぶか）

### Phase 0: Git / GitHub の土台

| # | タスク | 作るもの | 学べること |
|---|---|---|---|
| 0-1 | ✅ リポジトリ名と公開範囲を決める（claude-code-learning / public） | 決定事項（README に記載） | public にする場合の情報管理の判断（社名・内部情報・鍵を出さない） |
| 0-2 | GitHub にリポジトリを作成し、既存の生成物を初回コミット | リポジトリ、初回コミット | Claude Code からの Git 操作、コミットメッセージの書き方 |
| 0-3 | `.gitignore` と秘匿情報の点検 | ルートの `.gitignore`（`*.tfstate*`, `terraform.tfvars`, `.terraform/`, `.env`, `CLAUDE.local.md`） | 「コミットしてはいけないもの」の型。`.terraform.lock.hcl` はコミットする側である理由 |
| 0-4 | Go モジュールパスを実リポジトリに合わせる | `go.mod` の `github.com/example/...` → `github.com/abe-portfolio/<repo>/...` | Go のモジュールパスとリポジトリの関係 |
| 0-5 | GitHub Actions で CI を作る | `go build` / `go vet` / `terraform fmt -check` / `terraform validate` のワークフロー | Claude Code に CI を書かせてレビューする流れ |
| 0-6 | ブランチ運用と PR テンプレート | `main` 保護ルール、`.github/pull_request_template.md` | 「ブランチ → PR → レビュー → マージ」を Claude Code と回す業務フロー |

### Phase 1: CLAUDE.md を使いこなす

| # | タスク | 作るもの | 学べること |
|---|---|---|---|
| 1-1 | 使い分けガイドを書く | `docs/claude-md-skills-plugins.md` | CLAUDE.md（常に読まれる前提知識）、Skills（必要なときだけ読まれる手順書）、プラグイン（Skills・コマンド・フック・MCP をまとめて配布する単位）の違い |
| 1-2 | リポジトリ用 CLAUDE.md を作る | `CLAUDE.md`（ビルド・テスト手順、Go のコーディング規約、禁止事項） | 何を書くと効き、何を書くと逆効果か（長すぎる・曖昧すぎる記述の弊害） |
| 1-3 | `/init` の出力と手書き版を比べる | 比較メモ | 自動生成に任せる部分と人が決める部分の境界 |
| 1-4 | 個人用 `~/.claude/CLAUDE.md` を整える | 個人設定（Git 管理しない） | チーム共有と個人設定の分離 |
| 1-5 | `settings.json` で権限とフックを設定 | `.claude/settings.json` | 許可コマンドの絞り込み、フックによる自動 `gofmt` などのガードレール |

### Phase 2: Skills とプラグイン

| # | タスク | 作るもの | 学べること |
|---|---|---|---|
| 2-1 | 最初の Skill を作る | `.claude/skills/go-review/SKILL.md`（Go のレビュー観点） | `SKILL.md` の構造、description が「いつ使われるか」を決める仕組み |
| 2-2 | スクリプト付き Skill を作る | `.claude/skills/tf-check/`（`terraform fmt` / `validate` を走らせる手順とスクリプト） | Skill に手順だけでなく実行物を同梱する設計 |
| 2-3 | Skills の GitHub 管理ガイドとテンプレート | `docs/skills-on-github.md`、Skill テンプレート | バージョン管理、レビュー、命名規則、CI で SKILL.md の形式を検証する方法 |
| 2-4 | Skills をプラグインにまとめる | `plugins/<name>/`（`.claude-plugin/plugin.json` 付き） | Skill 単体とプラグインの使い分け、配布の単位 |
| 2-5 | 自分用マーケットプレイスとして公開 | マーケットプレイス定義、インストール手順 | チームへの配布方法（`/plugin` からのインストール） |

### Phase 3: マルチエージェントを動かす

| # | タスク | 作るもの | 学べること |
|---|---|---|---|
| 3-1 | ローカルで 3 パターンを実行 | 実行ログ、README への結果追記 | 実際の API 挙動、トークン量とコストの感覚、Structured Outputs の効き方 |
| 3-2 | 安いモデルとの比較 | `CLAUDE_MODEL` を変えた実行結果の比較表 | タスクごとのモデル選定（品質とコストのトレードオフ） |
| 3-3 | テストを追加 | `internal/llm` をモック化したユニットテスト | LLM を含むコードのテスト設計（外部 API を差し替える境界） |
| 3-4 | GCP にデプロイ | Terraform apply、Cloud Run Job 実行 | Secret Manager で鍵を扱う、2 段階 apply、Cloud Logging での確認 |
| 3-5 | Claude Code のサブエージェントで同じ構成を再現 | `.claude/agents/` の定義 | 「自作コードで組む」と「Claude Code の機能で組む」の使い分け |

### Phase 4: Go で MCP サーバーを作る

| # | タスク | 作るもの | 学べること |
|---|---|---|---|
| 4-1 | SDK を選定 | 選定メモ（公式 `go-sdk` と `mcp-go` の比較） | SDK の成熟度・保守体制の見方 |
| 4-2 | 最小の MCP サーバー（stdio） | `mcp-server/`（ツール 1 つ、例: 社内 API の検索を模したもの） | MCP の基本概念（tools / resources / prompts）、JSON-RPC の流れ |
| 4-3 | Claude Code に接続 | `.mcp.json`（プロジェクト共有）、`claude mcp add` の手順 | スコープ（local / project / user）の違い、チームで共有する方法 |
| 4-4 | 実在する「MCP の無いサービス」をラップ | 公開 API を呼ぶツール群 | 入力スキーマ設計、エラーの返し方、LLM が使いやすいツール説明の書き方 |
| 4-5 | テストと CI | Go のテスト、CI への追加 | MCP サーバーのテスト方法 |
| 4-6 | リモート化（任意） | Streamable HTTP 版を Cloud Run Service にデプロイ（Terraform） | 認証付きリモート MCP、stdio との違い |

### Phase 5: 業務水準への仕上げ

| # | タスク | 作るもの | 学べること |
|---|---|---|---|
| 5-1 | MCP サーバーのセキュリティレビュー | 脅威と対策のメモ | プロンプトインジェクション、ツールの権限過多、秘密情報の漏えい対策 |
| 5-2 | Claude Code で PR レビューを回す | `/code-review` や GitHub 連携での運用記録 | AI レビューを人のレビューにどう組み込むか |
| 5-3 | 学習ログと README の整理 | ルート README、各 Phase の振り返り | 第三者（採用担当）に伝わる見せ方 |

---

## Step 5: 次にやること

1. **リポジトリ名と公開範囲（public / private）を決めてください。** この点は別途確認しています。
2. 決まったら Phase 0 の 0-2〜0-5 を一気に進めます。リポジトリ作成と push は、外部に公開される操作なので、実行前に確認を取ります。
3. その後は Phase 1 → 2 → 4 を優先し、Phase 3（API 実行・デプロイ）は API キーと GCP プロジェクトの準備ができたタイミングで並行して進めるのがおすすめです。

## 補足（確証がない点）

- 各 Phase の所要日数は推測です。
- Skills・プラグイン・MCP は更新が速い分野です。各 Phase の着手時に公式ドキュメントで最新の仕様を確認してから進めます。
