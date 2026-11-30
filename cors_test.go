package simplehttp

import "testing"

func TestGetAllowedOrigin(t *testing.T) {
	tests := []struct {
		name    string
		allowed []string
		origin  string
		want    string
	}{
		{"empty allow list keeps legacy allow-all", nil, "https://app.example.com", "*"},
		{"no origin header", []string{"https://app.example.com"}, "", ""},
		{"exact match", []string{"https://app.example.com"}, "https://app.example.com", "https://app.example.com"},
		{"wildcard echoes origin", []string{"*"}, "https://x.example.com", "https://x.example.com"},
		{"non-matching origin denies", []string{"https://good.example.com"}, "https://evil.example.com", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := getAllowedOrigin(tc.allowed, tc.origin); got != tc.want {
				t.Fatalf("getAllowedOrigin(%v, %q) = %q, want %q", tc.allowed, tc.origin, got, tc.want)
			}
		})
	}
}
