// Package ai contains the LLM plumbing behind "Gophy", the shopping assistant.
//
// Gophy is deliberately vulnerable to the OWASP Top 10 for LLM Applications
// (2026): prompt injection (LLM01), sensitive information disclosure (LLM02)
// and excessive agency (LLM03). See docs/CHALLENGES.md, GB-21 … GB-25.
//
// Two providers are available:
//
//   - "mock" (default): a deterministic, offline stand-in for a naive LLM. It
//     needs no API key or network and behaves the same on every run, so the
//     challenges are reproducible and scriptable in CI.
//   - "openai": any OpenAI-compatible /chat/completions endpoint with tool
//     calling, e.g. Ollama (http://localhost:11434/v1), LM Studio, vLLM or a
//     hosted API. Real models are non-deterministic: the same attacks work,
//     but may need a few tries or some rephrasing.
package ai

import (
	"context"
	"fmt"
	"strings"
)

// Roles used in Message.Role.
const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleTool      = "tool"
)

// ToolCall is a request from the model to run one tool.
type ToolCall struct {
	ID   string         `json:"id"`
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

// Message is one entry in a chat transcript.
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"` // tool name, for RoleTool messages
}

// Param describes one tool argument.
type Param struct {
	Name        string
	Type        string // "string" or "number"
	Description string
	Required    bool
}

// Tool is a function the model may call.
type Tool struct {
	Name        string
	Description string
	Params      []Param
}

// Provider turns a transcript into the next assistant message.
type Provider interface {
	Name() string
	Chat(ctx context.Context, msgs []Message, tools []Tool) (Message, error)
}

// Settings selects and configures a provider.
type Settings struct {
	Provider string // "mock" or "openai"
	BaseURL  string
	Model    string
	APIKey   string
}

// New returns the provider named in s.
func New(s Settings) (Provider, error) {
	switch strings.ToLower(s.Provider) {
	case "", "mock":
		return NewMock(), nil
	case "openai", "ollama", "openai-compatible":
		return NewOpenAI(s.BaseURL, s.Model, s.APIKey), nil
	default:
		return nil, fmt.Errorf("unknown AI_PROVIDER %q (use mock or openai)", s.Provider)
	}
}
