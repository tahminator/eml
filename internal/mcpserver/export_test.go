package mcpserver

import (
	"context"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/eml/internal/domain"
	"github.com/tahminator/eml/internal/metrics"
)

type EchoInput struct {
	Text string `json:"text"`
	Mode string `json:"mode,omitempty"`
}

type EchoOutput struct {
	Text string `json:"text"`
}

func RegisterEchoTool(scope domain.Scope, name metrics.MCPTool, fail error) func() {
	previous := registrations

	registrations = append(slices.Clone(previous), registration{
		scope: scope,
		add: func(server *mcp.Server, tools *toolset) {
			definition := define[EchoInput, EchoOutput](name, "Echo", "Echoes text.", scope, map[string][]any{"mode": strings2any("a", "b")})

			if scope == domain.ScopeDraft {
				definition = defineDraft[EchoInput, EchoOutput](name, "Echo", "Echoes text.", false, nil)
			}

			addTool(server, tools, definition, func(_ context.Context, input EchoInput) (EchoOutput, error) {
				if fail != nil {
					return EchoOutput{}, fail
				}

				return EchoOutput{Text: input.Text}, nil
			})
		},
	})

	return func() { registrations = previous }
}

func PublicErrorText(err error) string {
	return publicError(context.Background(), metrics.ToolListMailboxes, domain.AccessGrant{}, err).Error()
}

func OutcomeOf(err error) metrics.ToolOutcome {
	return toolOutcomeOf(err)
}

func InvalidParams(text string) error {
	return invalidParams("%s", text)
}
