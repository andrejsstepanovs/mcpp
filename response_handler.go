package mcpp

import "sync"

// ResponseHandler manages responses by ID
type ResponseHandler struct {
	responses map[int]chan JSONRPCResponse
	mu        *sync.Mutex
}

func NewResponseHandler() *ResponseHandler {
	return &ResponseHandler{
		responses: make(map[int]chan JSONRPCResponse),
		mu:        &sync.Mutex{},
	}
}

func (h *ResponseHandler) Register(id int) chan JSONRPCResponse {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch := make(chan JSONRPCResponse, 1)
	h.responses[id] = ch
	return ch
}

func (h *ResponseHandler) Deliver(response JSONRPCResponse) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ch, ok := h.responses[response.ID]; ok {
		ch <- response
		close(ch)
		delete(h.responses, response.ID)
	}
}
