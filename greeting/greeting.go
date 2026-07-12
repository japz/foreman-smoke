package greeting

import "strings"

// Greeting returns a personalized greeting for the given name.
//
// Surrounding whitespace is trimmed from name. A non-empty name results in
// "Hello, <name>!" while an empty or whitespace-only name falls back to a
// default "Hello, world!" greeting.
func Greeting(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "Hello, world!"
	}
	return "Hello, " + name + "!"
}
