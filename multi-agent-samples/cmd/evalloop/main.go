// パターン③: 評価ループ型（Evaluator-Optimizer）
//
//	┌──────────── フィードバック ────────────┐
//	▼                                         │
//	Generator ──> ルール検査 ──> LLM 評価者 ──┴──> 合格なら終了
//
// 生成役と評価役を分け、合格条件を満たすか上限回数に達するまで繰り返します。
// 評価は「機械的に判定できるもの（ルール検査）」を先に、「主観的なもの（LLM 評価）」を後に置くと
// API 呼び出しを節約できます。
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/abe-portfolio/claude-code-learning/multi-agent-samples/internal/llm"
)

const defaultTask = "Go 製の社内向け CLI ツール「kakeibo」（家計簿を CSV で管理する）の README 冒頭に載せる、1 文のキャッチコピーを作ってください。"

type verdict struct {
	Score    int    `json:"score"`
	Pass     bool   `json:"pass"`
	Feedback string `json:"feedback"`
}

var verdictSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"score":    map[string]any{"type": "integer", "description": "1〜10 の点数"},
		"pass":     map[string]any{"type": "boolean"},
		"feedback": map[string]any{"type": "string", "description": "不合格の場合の具体的な改善指示"},
	},
	"required":             []string{"score", "pass", "feedback"},
	"additionalProperties": false,
}

func main() {
	task := flag.String("task", envOr("TASK", defaultTask), "生成させたいもの")
	maxChars := flag.Int("max-chars", 40, "ルール検査: 最大文字数")
	threshold := flag.Int("threshold", 8, "LLM 評価の合格点")
	maxIter := flag.Int("max-iter", 4, "最大試行回数（無限ループ防止）")
	flag.Parse()

	ctx := context.Background()
	c := llm.New()
	log.Printf("model=%s effort=%s", c.Model, c.Effort)

	const genSystem = "あなたはコピーライターです。指示に従い、キャッチコピーを 1 つだけ出力してください。前置きや説明、引用符は付けないでください。"
	const evalSystem = `あなたは厳しい編集者です。キャッチコピーを次の基準で 1〜10 点で採点してください。
- 製品が何をするものか一読で分かるか
- エンジニアに刺さる言葉選びか
- ありきたりな表現（「簡単」「便利」だけ等）に頼っていないか
基準をすべて満たす場合だけ高得点にしてください。`

	var feedback string
	for i := 1; i <= *maxIter; i++ {
		// --- Generator ---
		prompt := *task + fmt.Sprintf("\n制約: %d 文字以内。", *maxChars)
		if feedback != "" {
			prompt += "\n\n前回の案に対する評価者からのフィードバック:\n" + feedback + "\nこれを反映して改善してください。"
		}
		draft, err := c.Ask(ctx, genSystem, prompt)
		if err != nil {
			log.Fatalf("generator: %v", err)
		}
		draft = strings.TrimSpace(draft)
		fmt.Printf("\n--- 試行 %d ---\n案: %s\n", i, draft)

		// --- Evaluator 1: ルール検査（決定的・無料・高速） ---
		if n := utf8.RuneCountInString(draft); n > *maxChars {
			feedback = fmt.Sprintf("%d 文字でした。%d 文字以内に収めてください。", n, *maxChars)
			fmt.Printf("ルール検査: NG (%s)\n", feedback)
			continue
		}
		fmt.Println("ルール検査: OK")

		// --- Evaluator 2: LLM 評価者（主観的な品質） ---
		var v verdict
		if err := c.AskJSON(ctx, evalSystem,
			fmt.Sprintf("お題: %s\n\nキャッチコピー: %s\n\n%d 点以上なら pass=true にしてください。", *task, draft, *threshold),
			verdictSchema, &v); err != nil {
			log.Fatalf("evaluator: %v", err)
		}
		fmt.Printf("LLM 評価: %d 点 / pass=%v\nフィードバック: %s\n", v.Score, v.Pass, v.Feedback)

		// 合格判定は LLM の pass 自己申告だけに頼らず、コード側でも点数を確認します。
		if v.Pass && v.Score >= *threshold {
			fmt.Printf("\n✅ 合格（%d 回目）: %s\n", i, draft)
			return
		}
		feedback = v.Feedback
	}
	fmt.Printf("\n⚠️ %d 回で合格しませんでした。最後のフィードバック: %s\n", *maxIter, feedback)
	os.Exit(1)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
