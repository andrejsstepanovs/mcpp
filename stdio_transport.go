package mcpp

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/andrejsstepanovs/go-litellm/common"
)

type StdioTransport struct {
	config ServerConfig
}

func NewStdioTransport(config ServerConfig) *StdioTransport {
	return &StdioTransport{config: config}
}

// GetTools and CallTool methods are now handled by MCPSystem session pool

func (t *StdioTransport) startSession(_ context.Context) (*StdioSession, error) {
	cmd, err := t.createCommand()
	if err != nil {
		return nil, err
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	err = cmd.Start()
	if err != nil {
		return nil, fmt.Errorf("failed to start command: %w", err)
	}

	session := &StdioSession{
		cmd:      cmd,
		stdin:    stdin,
		stdout:   stdout,
		stderr:   stderr,
		handler:  NewResponseHandler(),
		protocol: NewProtocol(),
		ctx:      context.Background(), // Use background context for persistent sessions
	}

	session.startBackgroundTasks()
	//log.Printf("MCP Session: Started session with PID %d for command: %s %v", session.cmd.Process.Pid, t.config.Command, t.config.Args)

	if t.config.Command == "docker" {
		time.Sleep(2 * time.Second)
	} else {
		time.Sleep(500 * time.Millisecond) // Wait for server to be ready
	}

	return session, nil
}

func (t *StdioTransport) createCommand() (*exec.Cmd, error) {
	if t.config.Command == "" {
		return nil, fmt.Errorf("command cannot be empty")
	}

	if _, err := exec.LookPath(t.config.Command); err != nil {
		return nil, fmt.Errorf("command not found: %s", t.config.Command)
	}

	cmd := exec.Command(t.config.Command, t.config.Args...)

	if t.config.Env != nil {
		for k, v := range t.config.Env {
			cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
		}
	}

	return cmd, nil
}

// StdioSession represents an active stdio MCP session
type StdioSession struct {
	cmd        *exec.Cmd
	stdin      io.WriteCloser
	stdout     io.ReadCloser
	stderr     io.ReadCloser
	handler    *ResponseHandler
	protocol   *Protocol
	ctx        context.Context
	initResult *InitializeResult

	stderrDone chan struct{}
	readerDone chan error
}

func (s *StdioSession) startBackgroundTasks() {
	s.stderrDone = make(chan struct{})
	s.readerDone = make(chan error, 1)

	go s.readStderr()
	go s.readResponses()
}

func (s *StdioSession) readStderr() {
	defer close(s.stderrDone)
	scanner := bufio.NewScanner(s.stderr)
	for scanner.Scan() {
		// Log stderr if needed
	}
}

func (s *StdioSession) readResponses() {
	defer close(s.readerDone)
	scanner := bufio.NewScanner(s.stdout)

	for scanner.Scan() {
		select {
		case <-s.ctx.Done():
			s.readerDone <- s.ctx.Err()
			return
		default:
		}

		line := scanner.Text()
		if line == "" {
			continue
		}

		s.protocol.HandleResponse(line, s.handler)
	}

	if err := scanner.Err(); err != nil {
		s.readerDone <- fmt.Errorf("scanner error: %w", err)
	}
}

func (s *StdioSession) Initialize() (*InitializeResult, error) {
	result, err := s.protocol.Initialize(s.ctx, s.stdin, s.handler)
	if err == nil {
		s.initResult = result
	}
	return result, err
}

func (s *StdioSession) ListTools() ([]MCPTool, error) {
	return s.protocol.ListTools(s.ctx, s.stdin, s.handler)
}

func (s *StdioSession) CallTool(name string, args common.Arguments) (*ToolCallResult, error) {
	return s.protocol.CallTool(s.ctx, s.stdin, s.handler, name, args)
}

func (s *StdioSession) isAlive() bool {
	if s.cmd.Process == nil {
		return false
	}

	// Use syscall to check if process exists
	// This works reliably across platforms including macOS
	process, err := os.FindProcess(s.cmd.Process.Pid)
	if err != nil {
		return false
	}

	// Try to send signal 0 (null signal) to check if process exists
	// Signal 0 doesn't actually send a signal, just checks if the process exists
	err = process.Signal(syscall.Signal(0))
	return err == nil
}

func (s *StdioSession) Close() {
	if s.cmd.Process != nil {
		err := s.cmd.Process.Kill()
		if err != nil {
			log.Printf("MCP Session: Error killing process: %v", err)
		}
	}
	s.stdin.Close()
	s.stdout.Close()
	s.stderr.Close()
	err := s.cmd.Wait()
	if err != nil {
		log.Printf("MCP Session: Command wait error: %v", err)
	}
	<-s.stderrDone
}
