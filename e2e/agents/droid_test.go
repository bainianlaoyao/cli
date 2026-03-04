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
			name: "startup markers",
			content: `
ENTER to send • \\ + ENTER for a new line • @ to mention files
Current folder: /tmp/e2e-repo-123
`,
			want: true,
		},
		{
			name: "startup markers reversed order",
			content: `
Current folder: /tmp/e2e-repo-123
ENTER to send • \\ + ENTER for a new line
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
		{
			name: "only ENTER to send without Current folder",
			content: `
ENTER to send • \\ + ENTER for a new line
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

func TestDroidStartupConfigFromEnv_Defaults(t *testing.T) {
	t.Setenv("E2E_DROID_STARTUP_TIMEOUT", "")
	t.Setenv("E2E_DROID_STARTUP_ATTEMPTS", "")
	t.Setenv("E2E_DROID_WARMUP", "")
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
	if cfg.warmupTimeout != 60*time.Second {
		t.Fatalf("warmupTimeout=%s, want 60s", cfg.warmupTimeout)
	}
}

func TestDroidStartupConfigFromEnv_Overrides(t *testing.T) {
	t.Setenv("CI", "1")
	t.Setenv("E2E_DROID_STARTUP_TIMEOUT", "2m15s")
	t.Setenv("E2E_DROID_STARTUP_ATTEMPTS", "5")
	t.Setenv("E2E_DROID_WARMUP", "0")
	t.Setenv("E2E_DROID_WARMUP_TIMEOUT", "45s")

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
	if cfg.warmupTimeout != 45*time.Second {
		t.Fatalf("warmupTimeout=%s, want 45s", cfg.warmupTimeout)
	}
}
