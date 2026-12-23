package domain

import "testing"

func TestLoginLimit_Exceeded(t *testing.T) {
	tests := []struct {
		name     string
		limit    LoginLimit
		failures int
		want     bool
	}{
		{"10th for a username", UsernameLoginLimit("alice"), 10, false},
		{"11th for a username", UsernameLoginLimit("alice"), 11, true},
		{"30th from an address", IPLoginLimit("203.0.113.7"), 30, false},
		{"31st from an address", IPLoginLimit("203.0.113.7"), 31, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.limit.Exceeded(tt.failures); got != tt.want {
				t.Errorf("Exceeded(%d) = %v, want %v", tt.failures, got, tt.want)
			}
		})
	}
}

// Someone may pick an IP address as their username. The two must not share a count.
func TestLoginLimit_UsernameAndIPKeysDiffer(t *testing.T) {
	const same = "203.0.113.7"
	if UsernameLoginLimit(same).Key == IPLoginLimit(same).Key {
		t.Error("a username and an IP address with the same text share a key")
	}
}
