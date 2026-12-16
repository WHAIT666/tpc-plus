package tutor

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Claude calls the Claude API.
type Claude struct {
	// BaseURL replaces the API's address, for tests.
	BaseURL string
}

// callTimeout is for one call; the server limits them all together.
const callTimeout = 20 * time.Second

// Reply implements Model.
//
// A refusal is returned as it is, without falling back to another model: a
// question a model will not answer is one for an adult.
func (c Claude) Reply(ctx context.Context, key, model string, maxTokens int64, p Prompt) (Reply, error) {
	opts := []option.RequestOption{option.WithAPIKey(key), option.WithMaxRetries(1), option.WithRequestTimeout(callTimeout)}
	if c.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(c.BaseURL))
	}
	client := anthropic.NewClient(opts...)

	var messages []anthropic.MessageParam
	for _, t := range p.Turns {
		messages = append(messages,
			anthropic.NewUserMessage(anthropic.NewTextBlock(t.Question)),
			anthropic.NewAssistantMessage(anthropic.NewTextBlock(t.Reply)))
	}
	messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock(p.Ask)))

	resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     model,
		MaxTokens: maxTokens,
		System:    []anthropic.TextBlockParam{{Text: p.System}},
		Messages:  messages,
		// Short answers about 5th-grade maths: low effort is enough, and quick.
		OutputConfig: anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffortLow},
	})
	if err != nil {
		return Reply{}, fmt.Errorf("claude: %w", err)
	}

	out := Reply{
		Refused: resp.StopReason == anthropic.StopReasonRefusal,
		Usage: Usage{
			Input:  resp.Usage.InputTokens + resp.Usage.CacheCreationInputTokens + resp.Usage.CacheReadInputTokens,
			Output: resp.Usage.OutputTokens,
		},
	}
	if resp.StopReason == anthropic.StopReasonMaxTokens {
		return out, nil // cut in the middle: no text is better than half
	}
	var text []string
	for _, block := range resp.Content {
		if b, ok := block.AsAny().(anthropic.TextBlock); ok {
			text = append(text, b.Text)
		}
	}
	out.Text = strings.Join(text, " ")
	return out, nil
}
