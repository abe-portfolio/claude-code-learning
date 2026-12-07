// パターン②: パイプライン型（Prompt Chaining）
//
//	入力 ──> [要件抽出] ──> [設計] ──> [レビュー] ──> 出力
//
// 前段エージェントの出力を、そのまま次段エージェントの入力にする直列構成です。
// 各段は 1 つの責務だけを持つため、プロンプトが短く保て、段ごとに差し替えやテストができます。
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/abe-portfolio/claude-code-learning/multi-agent-samples/internal/llm"
)

const defaultInput = `【定例メモ】
・営業から「顧客ごとの請求書PDFを月末に自動で作ってほしい」と要望
・経理は freee に CSV で取り込みたいらしい
・個人情報が入るのでアクセス制御は厳しめに
・月末だけ負荷が高い。普段はほぼ使わない
・来月中にはプロトタイプが見たい`

// stage は 1 つのエージェント（役割 = system プロンプト）を表します。
type stage struct {
	Name   string
	System string
}

var stages = []stage{
	{
		Name:   "要件抽出",
		System: "あなたはプロダクトマネージャーです。入力されたメモから、機能要件と非機能要件を箇条書きで抽出してください。推測で補った項目には（推測）と付けてください。要件以外は出力しないでください。",
	},
	{
		Name:   "設計",
		System: "あなたは GCP に詳しいソフトウェアアーキテクトです。入力された要件を満たす最小構成のシステム設計（使う GCP サービス、コンポーネント、データの流れ）を Markdown で書いてください。言語は Go とします。",
	},
	{
		Name:   "レビュー",
		System: "あなたは厳しめのシニアエンジニアです。入力された設計をレビューし、(1) 要件の抜け漏れ、(2) セキュリティ上の懸念、(3) コスト上の懸念 を指摘し、最後に修正済みの設計の要点を 5 行以内でまとめてください。",
	},
}

func main() {
	input := flag.String("input", envOr("INPUT", defaultInput), "パイプラインへの最初の入力")
	flag.Parse()

	ctx := context.Background()
	c := llm.New()
	log.Printf("model=%s effort=%s", c.Model, c.Effort)

	current := *input
	for i, s := range stages {
		log.Printf("stage %d/%d: %s", i+1, len(stages), s.Name)
		out, err := c.Ask(ctx, s.System, current)
		if err != nil {
			log.Fatalf("stage %q: %v", s.Name, err)
		}
		// ゲート: 前段の出力が空なら後段に流さず止める（パイプラインの品質ゲートの最小例）
		if strings.TrimSpace(out) == "" {
			log.Fatalf("stage %q の出力が空でした", s.Name)
		}
		fmt.Printf("\n========== [%d] %s ==========\n%s\n", i+1, s.Name, out)
		current = out // ★ ここがパイプラインの本質: 出力 → 次の入力
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
