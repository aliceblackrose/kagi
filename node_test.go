package kagi

import (
	"errors"
	"testing"
)

func TestParse(t *testing.T) {
	for _, raw := range []string{"*", "discord.member.ban", "moderation.*", "a_b.c-2", "0"} {
		if n, err := Parse(raw); err != nil || string(n) != raw {
			t.Errorf("Parse(%q) = %q, %v", raw, n, err)
		}
	}
	for _, raw := range []string{"", ".", "a.", ".a", "a..b", "A", " a", "a ", "a.*.b", "a*", "*.*", "é", "a/b"} {
		if _, err := Parse(raw); !errors.Is(err, ErrInvalidNode) {
			t.Errorf("Parse(%q) error = %v", raw, err)
		}
	}
}

func TestMatch(t *testing.T) {
	tests := []struct {
		pattern Node
		request Node
		want    bool
	}{
		{"a.b", "a.b", true},
		{"a.b", "a.b.c", false},
		{"a.*", "a.b", true},
		{"a.*", "a.b.c", true},
		{"a.*", "a", false},
		{"a.*", "ab.c", false},
		{"*", "a", true},
		{"*", "*", false},
		{"a.*", "a.*", false},
		{"*", "a..b", false},
		{"a*", "a.b", false},
	}
	for _, tt := range tests {
		if got := tt.pattern.Match(tt.request); got != tt.want {
			t.Errorf("%q.Match(%q) = %t, want %t", tt.pattern, tt.request, got, tt.want)
		}
	}
}
