package name

import "testing"

func TestLimitPreservesNames(t *testing.T) {
	for _, test := range []struct {
		input string
		count int
		want  string
	}{
		{"short", 12, "short"},
		{"example-service", 15, "example-s-f4bc9"},
		{"example-service", 13, "example-f4bc9"},
		{"abcdef", 6, "-e80b5"},
	} {
		if got := Limit(test.input, test.count); got != test.want {
			t.Errorf("Limit(%q, %d) = %q, want %q", test.input, test.count, got, test.want)
		}
	}
}
