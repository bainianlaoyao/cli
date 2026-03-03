package testutil

import (
	"context"
	"testing"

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

func TestShouldTreatInitialDroidPromptTimeoutAsReady(t *testing.T) {
	t.Parallel()

	droid := fakeAgent{name: "factoryai-droid", prompt: `⛬|[│|] >`}
	s := &RepoState{Agent: droid}
	content := "ENTER to send • \\ + ENTER for a new line • @ to mention files\nCurrent folder: /tmp/e2e-repo-1"

	if !s.shouldTreatInitialDroidPromptTimeoutAsReady(droid.prompt, content) {
		t.Fatal("expected fallback to be enabled for initial droid prompt wait")
	}
}

func TestShouldTreatInitialDroidPromptTimeoutAsReady_DisabledAfterSend(t *testing.T) {
	t.Parallel()

	droid := fakeAgent{name: "factoryai-droid", prompt: `⛬|[│|] >`}
	s := &RepoState{Agent: droid, lastSentInput: "create file"}
	content := "ENTER to send\nCurrent folder: /tmp/e2e-repo-1"

	if s.shouldTreatInitialDroidPromptTimeoutAsReady(droid.prompt, content) {
		t.Fatal("did not expect fallback after input has been sent")
	}
}

func TestShouldTreatInitialDroidPromptTimeoutAsReady_DisabledForOtherAgents(t *testing.T) {
	t.Parallel()

	other := fakeAgent{name: "claude-code", prompt: `❯`}
	s := &RepoState{Agent: other}
	content := "ENTER to send\nCurrent folder: /tmp/e2e-repo-1"

	if s.shouldTreatInitialDroidPromptTimeoutAsReady(other.prompt, content) {
		t.Fatal("did not expect fallback for non-droid agents")
	}
}

func TestFakeAgentInterfaceParity(t *testing.T) {
	t.Parallel()
	var _ agents.Agent = fakeAgent{}
}
