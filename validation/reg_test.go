package validation

import "testing"

func TestContactPatterns(t *testing.T) {
	if MatchMobile("1----------") || !MatchMobile("13800000000") {
		t.Error("mobile must contain eleven digits")
	}
	if !MatchEmail("user@"+"example.technology") || MatchEmail("user@"+"example.") {
		t.Error("invalid email suffix handling")
	}
}
