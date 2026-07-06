package endpoints

import "testing"

func TestRedactToken(t *testing.T) {
	cases := []struct {
		name  string
		token string
		want  string
	}{
		{"long token", "61d4d36eabcdef0123456789", "61d4...6789"},
		{"exactly 8", "12345678", "****"},
		{"short", "abc", "****"},
		{"empty", "", "****"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := redactToken(c.token); got != c.want {
				t.Errorf("redactToken(%q) = %q, want %q", c.token, got, c.want)
			}
		})
	}
}
