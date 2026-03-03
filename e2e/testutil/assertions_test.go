package testutil

import (
	"testing"
	"time"
)

func TestScaledByMultiplier(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		base       time.Duration
		multiplier float64
		want       time.Duration
	}{
		{name: "normal", base: 20 * time.Second, multiplier: 2.0, want: 40 * time.Second},
		{name: "fractional", base: 20 * time.Second, multiplier: 1.5, want: 30 * time.Second},
		{name: "zero", base: 20 * time.Second, multiplier: 0, want: 20 * time.Second},
		{name: "negative", base: 20 * time.Second, multiplier: -1, want: 20 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := scaledByMultiplier(tt.base, tt.multiplier)
			if got != tt.want {
				t.Fatalf("scaledByMultiplier(%s, %v) = %s, want %s", tt.base, tt.multiplier, got, tt.want)
			}
		})
	}
}
