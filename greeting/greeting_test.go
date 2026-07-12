package greeting

import "testing"

func TestGreeting(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"normal name", "Ada", "Hello, Ada!"},
		{"surrounding whitespace", "  Ada  ", "Hello, Ada!"},
		{"empty string", "", "Hello, world!"},
		{"whitespace only", "   \t\n", "Hello, world!"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Greeting(tc.in); got != tc.want {
				t.Fatalf("Greeting(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
