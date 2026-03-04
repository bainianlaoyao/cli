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

//nolint:nilnil // fakeAgent returns nil,nil to indicate "not supported" which is valid for test doubles
func (f fakeAgent) StartSession(context.Context, string) (agents.Session, error) { return nil, nil }
func (f fakeAgent) Bootstrap() error                                             { return nil }
func (f fakeAgent) IsTransientError(agents.Output, error) bool                   { return false }

func TestFakeAgentInterfaceParity(t *testing.T) {
	t.Parallel()
	var _ agents.Agent = fakeAgent{}
}
