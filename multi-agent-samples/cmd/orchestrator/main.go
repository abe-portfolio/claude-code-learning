// パターン①: オーケストレーター型（Orchestrator-Workers）
//
//	          ┌─> Worker A ─┐
//	Planner ──┼─> Worker B ─┼──> Synthesizer
//	          └─> Worker C ─┘
//
// 1. Planner（親）がタスクをサブタスクに分解する（JSON で受け取る）
// 2. Worker（子）がサブタスクを「並列に」処理する
// 3. Synthesizer（親）が結果を統合して最終回答を作る
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/abe-portfolio/claude-code-learning/multi-agent-samples/internal/llm"
)

const defaultTask = "社内向けの経費精算 Web API を Go + GCP (Cloud Run, Cloud SQL) で新規に作る。リリース前に確認すべき観点を整理してほしい。"

type subtask struct {
	Role        string `json:"role"`
	Instruction string `json:"instruction"`
}

type plan struct {
	Subtasks []subtask `json:"subtasks"`
}

// Structured Outputs 用の JSON Schema。additionalProperties:false と required が必須です。
var planSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"subtasks": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"role":        map[string]any{"type": "string", "description": "担当する専門家の役割名"},
					"instruction": map[string]any{"type": "string", "description": "その専門家への具体的な指示"},
				},
				"required":             []string{"role", "instruction"},
				"additionalProperties": false,
			},
		},
	},
	"required":             []string{"subtasks"},
	"additionalProperties": false,
}

func main() {
	task := flag.String("task", envOr("TASK", defaultTask), "処理させたいタスク")
	maxWorkers := flag.Int("workers", 3, "サブタスクの最大数")
	flag.Parse()

	ctx := context.Background()
	c := llm.New()
	log.Printf("model=%s effort=%s", c.Model, c.Effort)

	// --- 1. 分解（Planner） ---
	var p plan
	err := c.AskJSON(ctx,
		fmt.Sprintf("あなたはテックリードです。与えられたタスクを、互いに独立して並列に進められる最大 %d 個のサブタスクに分解してください。各サブタスクには担当する専門家の役割を付けてください。", *maxWorkers),
		*task, planSchema, &p)
	if err != nil {
		log.Fatalf("planner: %v", err)
	}
	if len(p.Subtasks) > *maxWorkers {
		p.Subtasks = p.Subtasks[:*maxWorkers]
	}
	for i, s := range p.Subtasks {
		log.Printf("subtask[%d] %s: %s", i, s.Role, s.Instruction)
	}

	// --- 2. 並列実行（Workers） ---
	// 各 Worker は独立したコンテキストで動くので、親のコンテキストを汚しません。
	results := make([]string, len(p.Subtasks))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(*maxWorkers)
	for i, s := range p.Subtasks {
		g.Go(func() error {
			out, err := c.Ask(gctx,
				fmt.Sprintf("あなたは「%s」です。指示された範囲だけを、箇条書き中心に簡潔に回答してください。", s.Role),
				fmt.Sprintf("全体のタスク: %s\n\nあなたの担当: %s", *task, s.Instruction))
			if err != nil {
				return fmt.Errorf("worker %d (%s): %w", i, s.Role, err)
			}
			results[i] = out
			log.Printf("worker[%d] %s done (%d chars)", i, s.Role, len([]rune(out)))
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		log.Fatal(err)
	}

	// --- 3. 統合（Synthesizer） ---
	var sb strings.Builder
	for i, s := range p.Subtasks {
		fmt.Fprintf(&sb, "## %s\n%s\n\n", s.Role, results[i])
	}
	final, err := c.Ask(ctx,
		"あなたはテックリードです。複数の専門家のレポートを統合し、重複を除き、優先度順のチェックリストとして日本語でまとめてください。",
		fmt.Sprintf("元のタスク: %s\n\n# 専門家レポート\n%s", *task, sb.String()))
	if err != nil {
		log.Fatalf("synthesizer: %v", err)
	}
	fmt.Println(final)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
