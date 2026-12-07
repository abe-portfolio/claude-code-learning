# claude-code-learning

Claude Code を **業務レベルで使いこなす** ための自己学習リポジトリです。
CLAUDE.md・Skills・プラグインの使い分けから、マルチエージェント構成、Go 製の自作 MCP サーバーまでを、
実際に動くコードとドキュメントとして段階的に積み上げていきます。

- 言語・基盤: Go / Google Cloud / Terraform
- 進め方と全タスク: [docs/roadmap.md](docs/roadmap.md)

## 進捗

| Phase | テーマ | 状態 |
|---|---|---|
| 0 | Git / GitHub の土台（.gitignore・CI） | 進行中 |
| 1 | CLAUDE.md を使いこなす | 未着手 |
| 2 | Skills とプラグイン（GitHub で管理・配布） | 未着手 |
| 3 | マルチエージェントを動かす（API 実行・GCP デプロイ） | サンプル実装済み（未実行） |
| 4 | Go で MCP サーバーを作る | 未着手 |
| 5 | 業務水準への仕上げ（セキュリティ・運用） | 未着手 |

## 構成

```
.
├── docs/                   # ロードマップ・ガイド
├── multi-agent-samples/    # マルチエージェント 3 パターン（Go + Terraform）
└── .github/workflows/      # CI（Go の build / vet / test、Terraform の fmt / validate）
```

## 秘密情報の扱い

このリポジトリは公開しています。API キー、Terraform の state や `*.tfvars`、`.env`、`CLAUDE.local.md` などは
[.gitignore](.gitignore) で除外しています。API キーは Secret Manager か環境変数で渡し、コードには書きません。
