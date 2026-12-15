package exid

import "testing"

func TestCheckUUID(t *testing.T) {
	if !CheckUUID(GenUUID()) || CheckUUID("invalid") || CheckUUID("") {
		t.Fatal("CheckUUID should accept generated UUIDs and reject malformed values")
	}
}
