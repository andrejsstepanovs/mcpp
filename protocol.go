package mcpp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/andrejsstepanovs/go-litellm/common"
)

type Protocol struct {
	nextID int
}

func NewProtocol() *Protocol {
	return &Protocol{nextID: 1}
}

func (p *Protocol) Initialize(ctx context.Context, stdin io.Writer, handler *ResponseHandler) (*InitializeResult, error) {
	requestID := p.nextID
	p.nextID++

	responseChan := handler.Register(requestID)

	request := JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      requestID,
		Method:  "initialize",
		Params: InitializeParams{
			ProtocolVersion: "2024-11-05",
			Capabilities: ClientCapabilities{
				Roots:    &RootsCapability{ListChanged: true},
				Sampling: &SamplingCapability{},
			},
			ClientInfo: ClientImplementation{
				Name:    "bobik-mcp-client",
				Version: "1.0.0",
			},
		},
	}

	if err := p.sendRequest(stdin, request); err != nil {
		return nil, err
	}

	// Send initialized notification
	if err := p.sendInitializedNotification(stdin); err != nil {
		return nil, err
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case response := <-responseChan:
		if response.Error != nil {
			return nil, fmt.Errorf("initialization error: %s", response.Error.Message)
		}

		var result InitializeResult
		if err := json.Unmarshal(response.Result, &result); err != nil {
			return nil, fmt.Errorf("failed to parse initialize result: %w", err)
		}

		return &result, nil
	}
}

func (p *Protocol) ListTools(ctx context.Context, stdin io.Writer, handler *ResponseHandler) ([]MCPTool, error) {
	requestID := p.nextID
	p.nextID++

	responseChan := handler.Register(requestID)

	request := JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      requestID,
		Method:  "tools/list",
		Params:  ToolsListParams{},
	}

	if err := p.sendRequest(stdin, request); err != nil {
		return nil, err
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case response := <-responseChan:
		if response.Error != nil {
			return nil, fmt.Errorf("tools/list error: %s", response.Error.Message)
		}

		var result ToolsListResult
		if err := json.Unmarshal(response.Result, &result); err != nil {
			return nil, fmt.Errorf("failed to parse tools list result: %w", err)
		}

		return result.Tools, nil
	}
}

func (p *Protocol) CallTool(ctx context.Context, stdin io.Writer, handler *ResponseHandler, name string, args common.Arguments) (*ToolCallResult, error) {
	requestID := p.nextID
	p.nextID++

	responseChan := handler.Register(requestID)

	request := JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      requestID,
		Method:  "tools/call",
		Params: ToolCallParams{
			Name:      name,
			Arguments: args,
		},
	}

	if err := p.sendRequest(stdin, request); err != nil {
		return nil, err
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case response := <-responseChan:
		if response.Error != nil {
			return nil, fmt.Errorf("tools/call error: %s (code: %d)", response.Error.Message, response.Error.Code)
		}

		var result ToolCallResult
		if err := json.Unmarshal(response.Result, &result); err != nil {
			return nil, fmt.Errorf("failed to parse tool call result: %w", err)
		}

		return &result, nil
	}
}

func (p *Protocol) sendRequest(stdin io.Writer, request JSONRPCRequest) error {
	data, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	if _, err := stdin.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write request: %w", err)
	}

	return nil
}

func (p *Protocol) sendInitializedNotification(stdin io.Writer) error {
	notification := JSONRPCNotification{
		JSONRPC: "2.0",
		Method:  "notifications/initialized",
	}

	data, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("failed to marshal notification: %w", err)
	}

	if _, err := stdin.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write notification: %w", err)
	}

	return nil
}

func (p *Protocol) HandleResponse(line string, handler *ResponseHandler) {
	var response JSONRPCResponse
	if err := json.Unmarshal([]byte(line), &response); err != nil {
		// Try parsing as notification
		var notification JSONRPCNotification
		if err := json.Unmarshal([]byte(line), &notification); err == nil {
			return // Ignore notifications
		}
		return
	}

	handler.Deliver(response)
}
