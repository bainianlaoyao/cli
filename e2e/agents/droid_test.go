package agents

import (
	"regexp"
	"testing"
	"time"
)

func TestDroidStartupReadyPattern(t *testing.T) {
	t.Parallel()

	re, err := regexp.Compile(droidStartupReadyPattern())
	if err != nil {
		t.Fatalf("compile pattern: %v", err)
	}

	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name: "prompt glyph",
			content: `
Auto (Med)
│ >
`,
			want: true,
		},
		{
			name: "startup markers without prompt",
			content: `
ENTER to send • \\ + ENTER for a new line • @ to mention files
Current folder: /tmp/e2e-repo-123
`,
			want: true,
		},
		{
			name: "splash only",
			content: `
█████████    █████████
You are standing in an open terminal. An AI awaits your commands.
`,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := re.MatchString(tt.content)
			if got != tt.want {
				t.Fatalf("match=%v, want %v", got, tt.want)
			}
		})
	}
}

func TestDroidPromptPattern_DoesNotMatchAssistantMarker(t *testing.T) {
	t.Parallel()

	re, err := regexp.Compile((&Droid{}).PromptPattern())
	if err != nil {
		t.Fatalf("compile prompt pattern: %v", err)
	}
	if re.MatchString("⛬ I'll create the file now") {
		t.Fatal("prompt pattern should not match assistant response marker")
	}
	if !re.MatchString("│ >") {
		t.Fatal("prompt pattern should match input prompt")
	}
}

func TestDroidStartupConfigFromEnv_Defaults(t *testing.T) {
	t.Setenv("E2E_DROID_STARTUP_TIMEOUT", "")
	t.Setenv("E2E_DROID_STARTUP_ATTEMPTS", "")
	t.Setenv("E2E_DROID_WARMUP", "")
	t.Setenv("E2E_DROID_HANDSHAKE_TIMEOUT", "")
	t.Setenv("E2E_DROID_HANDSHAKE_ATTEMPTS", "")
	t.Setenv("E2E_DROID_HANDSHAKE_RESTARTS", "")
	t.Setenv("CI", "")

	cfg := droidStartupConfigFromEnv()

	if cfg.timeout != 60*time.Second {
		t.Fatalf("timeout=%s, want 60s", cfg.timeout)
	}
	if cfg.attempts != 2 {
		t.Fatalf("attempts=%d, want 2", cfg.attempts)
	}
	if cfg.warmup {
		t.Fatal("warmup=true, want false")
	}
	if cfg.handshakeTimeout != 45*time.Second {
		t.Fatalf("handshakeTimeout=%s, want 45s", cfg.handshakeTimeout)
	}
	if cfg.handshakeAttempts != 2 {
		t.Fatalf("handshakeAttempts=%d, want 2", cfg.handshakeAttempts)
	}
	if cfg.handshakeRestarts != 1 {
		t.Fatalf("handshakeRestarts=%d, want 1", cfg.handshakeRestarts)
	}
}

func TestDroidStartupConfigFromEnv_Overrides(t *testing.T) {
	t.Setenv("CI", "1")
	t.Setenv("E2E_DROID_STARTUP_TIMEOUT", "2m15s")
	t.Setenv("E2E_DROID_STARTUP_ATTEMPTS", "5")
	t.Setenv("E2E_DROID_WARMUP", "0")
	t.Setenv("E2E_DROID_HANDSHAKE_TIMEOUT", "30s")
	t.Setenv("E2E_DROID_HANDSHAKE_ATTEMPTS", "4")
	t.Setenv("E2E_DROID_HANDSHAKE_RESTARTS", "2")

	cfg := droidStartupConfigFromEnv()

	if cfg.timeout != 135*time.Second {
		t.Fatalf("timeout=%s, want 2m15s", cfg.timeout)
	}
	if cfg.attempts != 5 {
		t.Fatalf("attempts=%d, want 5", cfg.attempts)
	}
	if cfg.warmup {
		t.Fatal("warmup=true, want false")
	}
	if cfg.handshakeTimeout != 30*time.Second {
		t.Fatalf("handshakeTimeout=%s, want 30s", cfg.handshakeTimeout)
	}
	if cfg.handshakeAttempts != 4 {
		t.Fatalf("handshakeAttempts=%d, want 4", cfg.handshakeAttempts)
	}
	if cfg.handshakeRestarts != 2 {
		t.Fatalf("handshakeRestarts=%d, want 2", cfg.handshakeRestarts)
	}
}
