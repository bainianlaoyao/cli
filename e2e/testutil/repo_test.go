package testutil

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/entireio/cli/e2e/agents"
)

type fakeAgent struct {
	name   string
	prompt string
}

func (f fakeAgent) Name() string               { return f.name }
func (f fakeAgent) Binary() string             { return "fake" }
func (f fakeAgent) EntireAgent() string        { return f.name }
func (f fakeAgent) PromptPattern() string      { return f.prompt }
func (f fakeAgent) TimeoutMultiplier() float64 { return 1.0 }
func (f fakeAgent) RunPrompt(context.Context, string, string, ...agents.Option) (agents.Output, error) {
	return agents.Output{}, nil
}
func (f fakeAgent) StartSession(context.Context, string) (agents.Session, error) { return nil, nil }
func (f fakeAgent) Bootstrap() error                                             { return nil }
func (f fakeAgent) IsTransientError(agents.Output, error) bool                   { return false }

type waitResponse struct {
	content string
	err     error
}

type fakeSession struct {
	waitCalls     []string
	sendCalls     []string
	waitResponses []waitResponse
}

func (f *fakeSession) Send(input string) error {
	f.sendCalls = append(f.sendCalls, input)
	return nil
}

func (f *fakeSession) WaitFor(pattern string, _ time.Duration) (string, error) {
	f.waitCalls = append(f.waitCalls, pattern)
	if len(f.waitResponses) == 0 {
		return "", errors.New("unexpected wait call")
	}
	resp := f.waitResponses[0]
	f.waitResponses = f.waitResponses[1:]
	return resp.content, resp.err
}

func (f *fakeSession) Capture() string { return "" }
func (f *fakeSession) Close() error    { return nil }

func TestShouldUseDroidHandshakeRecovery(t *testing.T) {
	t.Parallel()

	droid := fakeAgent{name: "factoryai-droid", prompt: `[│|] >`}
	s := &RepoState{Agent: droid}
	if !s.shouldUseDroidHandshakeRecovery(droid.prompt) {
		t.Fatal("expected droid prompt waits to use handshake recovery")
	}

	other := fakeAgent{name: "claude-code", prompt: `❯`}
	s = &RepoState{Agent: other}
	if s.shouldUseDroidHandshakeRecovery(other.prompt) {
		t.Fatal("did not expect non-droid agent to use handshake recovery")
	}
}

func TestRecoverDroidPromptTimeoutWithHandshake(t *testing.T) {
	t.Parallel()

	droid := fakeAgent{name: "factoryai-droid", prompt: `[│|] >`}
	logFile, err := os.CreateTemp("", "repo-test-log-*.txt")
	if err != nil {
		t.Fatalf("create temp log: %v", err)
	}
	defer func() { _ = os.Remove(logFile.Name()) }()
	defer func() { _ = logFile.Close() }()

	s := &RepoState{Agent: droid, ConsoleLog: logFile}
	session := &fakeSession{
		waitResponses: []waitResponse{
			{content: "ENTIRE_E2E_READY_123", err: nil},
			{content: "│ >", err: nil},
		},
	}

	content, err := s.recoverDroidPromptTimeoutWithHandshake(session, droid.prompt, 2*time.Second)
	if err != nil {
		t.Fatalf("recover handshake: %v", err)
	}
	if !strings.Contains(content, "│ >") {
		t.Fatalf("expected prompt content, got %q", content)
	}
	if len(session.sendCalls) != 1 {
		t.Fatalf("expected 1 handshake send, got %d", len(session.sendCalls))
	}
	if len(session.waitCalls) != 2 {
		t.Fatalf("expected 2 waits, got %d", len(session.waitCalls))
	}

	tokenRe := regexp.MustCompile(`ENTIRE_E2E_READY_[0-9]+`)
	token := tokenRe.FindString(session.sendCalls[0])
	if token == "" {
		t.Fatalf("handshake prompt missing token: %q", session.sendCalls[0])
	}
	if session.waitCalls[0] != regexp.QuoteMeta(token) {
		t.Fatalf("first wait pattern = %q, want quoted token %q", session.waitCalls[0], regexp.QuoteMeta(token))
	}
}

func TestRecoverDroidPromptTimeoutWithHandshake_HandshakeFailure(t *testing.T) {
	t.Parallel()

	droid := fakeAgent{name: "factoryai-droid", prompt: `[│|] >`}
	logFile, err := os.CreateTemp("", "repo-test-log-*.txt")
	if err != nil {
		t.Fatalf("create temp log: %v", err)
	}
	defer func() { _ = os.Remove(logFile.Name()) }()
	defer func() { _ = logFile.Close() }()

	s := &RepoState{Agent: droid, ConsoleLog: logFile}
	session := &fakeSession{
		waitResponses: []waitResponse{{content: "", err: errors.New("timeout")}},
	}

	_, err = s.recoverDroidPromptTimeoutWithHandshake(session, droid.prompt, 2*time.Second)
	if err == nil {
		t.Fatal("expected handshake recovery error")
	}
	if len(session.sendCalls) != 1 {
		t.Fatalf("expected 1 handshake send, got %d", len(session.sendCalls))
	}
}

func TestFakeAgentInterfaceParity(t *testing.T) {
	t.Parallel()
	var _ agents.Agent = fakeAgent{}
}
