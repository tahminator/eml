package mcpserver_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/tahminator/eml/internal/domain"
	"github.com/tahminator/eml/internal/mcpserver"
	"github.com/tahminator/eml/internal/metrics"
)

func TestToolsAreListedByScope(t *testing.T) {
	t.Cleanup(mcpserver.RegisterEchoTool(domain.ScopeRead, metrics.ToolListMailboxes, nil))
	t.Cleanup(mcpserver.RegisterEchoTool(domain.ScopeDraft, metrics.ToolCreateDraft, nil))

	readOnly, _ := newServer(t, []domain.Scope{domain.ScopeRead}, refusingLimiter{})
	both, _ := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeDraft}, refusingLimiter{})

	if got := toolNames(t, readOnly); !slices.Equal(got, []string{"list_mailboxes"}) {
		t.Errorf("read-only tools = %v", got)
	}

	if got := toolNames(t, both); !slices.Equal(got, []string{"create_draft", "list_mailboxes"}) {
		t.Errorf("read and draft tools = %v", got)
	}

	_, body := post(t, readOnly, bearer, "tools/call", map[string]any{"name": "create_draft", "arguments": map[string]any{"text": "x"}})
	if _, ok := body["error"]; !ok {
		t.Errorf("create_draft without eml:draft = %v, want a JSON-RPC error", body)
	}
}

func TestToolCallReturnsStructuredOutput(t *testing.T) {
	t.Cleanup(mcpserver.RegisterEchoTool(domain.ScopeRead, metrics.ToolListMailboxes, nil))

	server, _ := newServer(t, []domain.Scope{domain.ScopeRead}, refusingLimiter{})

	result := callTool(t, server, "list_mailboxes", map[string]any{"text": "hello"})

	content, _ := result["structuredContent"].(map[string]any)
	if content["text"] != "hello" {
		t.Errorf("result = %v", result)
	}
}

func TestToolErrorsAreSanitized(t *testing.T) {
	tests := map[string]struct {
		err     error
		want    string
		outcome metrics.ToolOutcome
	}{
		"invalid params": {err: mcpserver.InvalidParams("from must be a date"), want: "from must be a date", outcome: metrics.ToolOutcomeInvalidParams},
		"not found":      {err: fmt.Errorf("select: %w", domain.ErrNotFound), want: "not found", outcome: metrics.ToolOutcomeNotFound},
		"not allowed":    {err: fmt.Errorf("%w: mailbox is read only", domain.ErrNotAllowed), want: "mailbox is read only", outcome: metrics.ToolOutcomeInvalidParams},
		"internal":       {err: errors.New("pq: password=hunter2"), want: "internal error", outcome: metrics.ToolOutcomeError},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mcpserver.PublicErrorText(tt.err); got != tt.want {
				t.Errorf("public error = %q, want %q", got, tt.want)
			}

			if got := mcpserver.OutcomeOf(tt.err); got != tt.outcome {
				t.Errorf("outcome = %s, want %s", got, tt.outcome)
			}
		})
	}

	if mcpserver.OutcomeOf(nil) != metrics.ToolOutcomeSuccess {
		t.Error("nil error is not success")
	}
}

func TestToolDocumentsListRegisteredDefinitions(t *testing.T) {
	if got := mcpserver.ToolDocuments(); len(got) != 0 {
		t.Errorf("tool documents = %d, want none before tools are defined", len(got))
	}
}
