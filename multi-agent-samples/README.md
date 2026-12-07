# マルチエージェント 3 パターン ミニマムサンプル（Go / GCP / Terraform）

Claude API を使った、代表的な 3 つのマルチエージェント構成の最小実装です。
「どう配線するか」を見比べることが目的なので、各サンプルは 1 ファイル・150 行前後に収めています。

| パターン | ディレクトリ | 一言でいうと | 向いている場面 |
|---|---|---|---|
| ① オーケストレーター型 | [`cmd/orchestrator`](cmd/orchestrator/README.md) | 親が分解 → 子が**並列**処理 → 親が統合 | 観点が独立した調査・レビュー |
| ② パイプライン型 | [`cmd/pipeline`](cmd/pipeline/README.md) | A の出力 → B の入力 → C の入力（**直列**） | 手順が決まっている変換・加工 |
| ③ 評価ループ型 | [`cmd/evalloop`](cmd/evalloop/README.md) | 生成 ⇄ 評価を**合格まで繰り返す** | 品質基準が明確な生成物 |

## 構成

```
.
├── internal/llm/llm.go   # 共通: Claude 呼び出し（Ask / AskJSON）
├── cmd/orchestrator/     # ① オーケストレーター型
├── cmd/pipeline/         # ② パイプライン型
├── cmd/evalloop/         # ③ 評価ループ型
├── Dockerfile            # APP 引数で 3 つのどれかをビルド
├── cloudbuild.yaml       # 3 イメージをまとめてビルド
└── terraform/            # Cloud Run Job ×3 + Secret Manager + Artifact Registry
```

共通の設計ポイント（`internal/llm/llm.go`）:

- **1 エージェント = system プロンプト（役割）付きの 1 回の API 呼び出し** として表現しています。フレームワークは使わず、Go の関数と goroutine だけで配線しています。
- エージェント間で「機械が読む」受け渡し（計画・採点結果）は **Structured Outputs（JSON Schema）** で形を強制しています。
- モデルは既定で `claude-opus-5-5`。`CLAUDE_MODEL` / `CLAUDE_EFFORT` 環境変数で変更できます。
- 安全性分類器による拒否時に別モデルへ自動で振り替える **server-side fallback（beta）** を有効にしています。不要なら `llm.go` の `Fallbacks` と `Betas` の 2 行を消してください。

## ローカルで動かす

前提: Go 1.25 以上。

```bash
# 認証（どちらか）
ant auth login                       # Claude Console アカウントでブラウザ認証
export ANTHROPIC_API_KEY=sk-ant-...  # または API キー

go mod download
go run ./cmd/orchestrator
go run ./cmd/pipeline
go run ./cmd/evalloop

# お題を変える / 安いモデルで試す
go run ./cmd/orchestrator -task "Cloud Run のコスト最適化の観点を洗い出して"
CLAUDE_MODEL=claude-haiku-5-5 go run ./cmd/evalloop -max-chars 30
```

> 注意: Claude Code の `/login` が期限切れの警告を出している場合は、先に `/login` し直してください。そのまま `ant auth login` すると Claude Code がこの認証に切り替わり、Console 側の課金になることがあります。

## GCP にデプロイする（Cloud Run Jobs）

イメージが無いと Cloud Run Job を作れないため、**2 段階で apply** します。

```bash
cd terraform
cp terraform.tfvars.example terraform.tfvars   # project_id を書き換え
terraform init

# 1) 土台（API 有効化・Artifact Registry・Secret・SA）だけ作る
terraform apply -var create_jobs=false

# 2) API キーを Secret Manager に入れる（tfstate にキーを残さないため gcloud で）
printf '%s' "$ANTHROPIC_API_KEY" | gcloud secrets versions add anthropic-api-key --data-file=-

# 3) イメージをビルドして push
cd .. && gcloud builds submit --config cloudbuild.yaml .

# 4) Job を作る
cd terraform && terraform apply

# 5) 実行（引数を変えたい場合は --args で上書き）
gcloud run jobs execute multi-agent-orchestrator --region asia-northeast1 --wait
gcloud run jobs execute multi-agent-evalloop --region asia-northeast1 --args="-max-chars=30" --wait
# ログは Cloud Logging か、出力された URL から確認
```

片付け: `terraform destroy`（Secret ごと削除されます）。

## なぜ Cloud Run **Job** なのか

3 サンプルはいずれも「起動 → 何回か API を呼ぶ → 結果を出して終了」するバッチです。HTTP を待ち受けるわけではないので Service ではなく Job を選んでいます。Web API として公開したくなったら、`main()` を HTTP ハンドラーに包んで Cloud Run Service にするのが次の一歩です。
