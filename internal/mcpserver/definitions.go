package mcpserver

import (
	"sync"

	"github.com/tahminator/eml/internal/metrics"
)

var definitionList []ToolDefinition

var Definitions = sync.OnceValue(func() map[metrics.MCPTool]ToolDefinition {
	definitions := make(map[metrics.MCPTool]ToolDefinition, len(definitionList))

	for _, definition := range definitionList {
		definitions[definition.Name] = definition
	}

	return definitions
})
