// Package llm は 3 つのサンプルで共通に使う、Claude API 呼び出しの薄いラッパーです。
// 各パターンの「配線」に集中できるよう、API の細かい設定はここに閉じ込めています。
package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

// DefaultModel は環境変数 CLAUDE_MODEL が未設定のときに使うモデルです。
// コストを抑えたい場合は CLAUDE_MODEL=claude-sonnet-5-5 や claude-haiku-5-5 を指定してください。
const DefaultModel = "claude-opus-5-5"

// Client は「1 エージェント = system プロンプト付きの 1 回の API 呼び出し」を表現する最小単位です。
type Client struct {
	api    anthropic.Client
	Model  string
	Effort anthropic.BetaOutputConfigEffort
}

// New は ANTHROPIC_API_KEY（または `ant auth login` のプロファイル）を使ってクライアントを作ります。
func New() *Client {
	model := os.Getenv("CLAUDE_MODEL")
	if model == "" {
		model = DefaultModel
	}
	effort := anthropic.BetaOutputConfigEffort(os.Getenv("CLAUDE_EFFORT"))
	if effort == "" {
		// Claude Opus 5.5 の既定は medium。明示しておくとモデル変更時も挙動が読みやすくなります。
		effort = anthropic.BetaOutputConfigEffortMedium
	}
	return &Client{api: anthropic.NewClient(), Model: model, Effort: effort}
}

func (c *Client) params(system, user string) anthropic.BetaMessageNewParams {
	return anthropic.BetaMessageNewParams{
		Model:     c.Model,
		MaxTokens: 16000,
		System:    []anthropic.BetaTextBlockParam{{Text: system}},
		Messages: []anthropic.BetaMessageParam{
			anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(user)),
		},
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: c.Effort},
		// 安全性分類器でリクエストが拒否された場合に、サーバー側で別モデルに自動で振り替える設定です。
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
	}
}

// Ask は system（エージェントの役割）と user（入力）を渡し、テキストの回答を返します。
func (c *Client) Ask(ctx context.Context, system, user string) (string, error) {
	return c.send(ctx, c.params(system, user))
}

// AskJSON は Structured Outputs で JSON Schema に沿った回答を強制し、out にデコードします。
// エージェント同士の受け渡しを「機械が読める形」にするのがマルチエージェントの安定化のコツです。
func (c *Client) AskJSON(ctx context.Context, system, user string, schema map[string]any, out any) error {
	p := c.params(system, user)
	p.OutputConfig.Format = anthropic.BetaJSONOutputFormatParam{Schema: schema}
	text, err := c.send(ctx, p)
	if err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(text), out); err != nil {
		return fmt.Errorf("JSON のデコードに失敗しました: %w\n%s", err, text)
	}
	return nil
}

func (c *Client) send(ctx context.Context, p anthropic.BetaMessageNewParams) (string, error) {
	resp, err := c.api.Beta.Messages.New(ctx, p)
	if err != nil {
		return "", err
	}
	switch resp.StopReason {
	case anthropic.BetaStopReasonRefusal:
		return "", fmt.Errorf("モデルが回答を拒否しました")
	case anthropic.BetaStopReasonMaxTokens:
		return "", fmt.Errorf("max_tokens に達して回答が途中で切れました")
	}
	var sb strings.Builder
	for _, block := range resp.Content {
		if t, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			sb.WriteString(t.Text)
		}
	}
	return sb.String(), nil
}
