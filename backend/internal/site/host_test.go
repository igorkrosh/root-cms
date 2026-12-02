package site

import (
	"strings"
	"testing"
)

func TestNormalizeHost(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
		ok   bool
	}{
		{name: "lowercase", in: "site-a.localhost", want: "site-a.localhost", ok: true},
		{name: "uppercase and trailing dot", in: "SITE-A.LocalHost.", want: "site-a.localhost", ok: true},
		{name: "port is stripped", in: "site-a.localhost:443", want: "site-a.localhost", ok: true},
		{name: "single label", in: "localhost", want: "localhost", ok: true},
		{name: "hyphens inside labels", in: "a-b.example.test", want: "a-b.example.test", ok: true},
		{name: "empty", in: "   ", ok: false},
		{name: "leading dot", in: ".example.com", ok: false},
		{name: "empty label", in: "example..com", ok: false},
		{name: "space", in: "exa mple.com", ok: false},
		{name: "unicode", in: "пример.рф", ok: false},
		{name: "leading hyphen", in: "-example.com", ok: false},
		{name: "trailing hyphen", in: "example-.com", ok: false},
		{name: "too long", in: strings.Repeat("a", 254), ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := normalizeHost(tt.in)
			if ok != tt.ok {
				t.Fatalf("normalizeHost(%q) ok = %v, want %v", tt.in, ok, tt.ok)
			}
			if got != tt.want {
				t.Errorf("normalizeHost(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
