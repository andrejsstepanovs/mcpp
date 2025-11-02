package mcpp

import (
	"github.com/andrejsstepanovs/go-litellm/mcp"
	"github.com/andrejsstepanovs/go-litellm/request"
	"github.com/andrejsstepanovs/go-litellm/response"
)

func ConvertMCPTools(serverName string, mcpTools []MCPTool) mcp.AvailableTools {
	var availableTools mcp.AvailableTools

	for _, mcpTool := range mcpTools {
		tool := mcp.AvailableTool{
			Type:        request.FunctionToolType,
			Name:        mcpTool.Name,
			Description: mcpTool.Description,
			McpInfo: mcp.AvailableToolMcpInfo{
				ServerName: serverName,
			},
		}

		if mcpTool.InputSchema != nil {
			tool.InputSchema = parseInputSchema(mcpTool.InputSchema)
		}

		availableTools = append(availableTools, tool)
	}

	return availableTools
}

func parseInputSchema(schema interface{}) mcp.AvailableToolInputSchema {
	inputSchema := mcp.AvailableToolInputSchema{}

	schemaMap, ok := schema.(map[string]interface{})
	if !ok {
		return inputSchema
	}

	if properties, hasProps := schemaMap["properties"].(map[string]interface{}); hasProps {
		toolProperties := make(map[string]mcp.AvailableToolProperty)
		for propName, propDef := range properties {
			if propDefMap, ok := propDef.(map[string]interface{}); ok {
				prop := mcp.AvailableToolProperty{}
				if desc, hasDesc := propDefMap["description"].(string); hasDesc {
					prop.Description = desc
				}
				if propType, hasType := propDefMap["type"].(string); hasType {
					prop.Type = propType
				}
				toolProperties[propName] = prop
			}
		}
		inputSchema.Properties = toolProperties
	}

	if required, hasRequired := schemaMap["required"].([]interface{}); hasRequired {
		var requiredFields []string
		for _, req := range required {
			if reqStr, ok := req.(string); ok {
				requiredFields = append(requiredFields, reqStr)
			}
		}
		inputSchema.Required = requiredFields
	}

	return inputSchema
}

func ConvertToolResponse(mcpResult *ToolCallResult) response.ToolResponses {
	var responses response.ToolResponses

	for _, content := range mcpResult.Content {
		toolResp := response.ToolResponse{
			Type: content.Type,
		}

		if content.Type == "text" {
			toolResp.Text = content.Text
		}

		if content.Annotations != nil {
			toolResp.Annotations = content.Annotations
		}

		responses = append(responses, toolResp)
	}

	if len(responses) == 0 {
		responses = append(responses, response.ToolResponse{
			Type: "text",
			Text: "",
		})
	}

	return responses
}
