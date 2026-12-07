package handler

import "testing"

func TestFormatUsesCSVContract(t *testing.T) {
	if got := format(90061); got != "25:01:01" {
		t.Fatalf("format(90061) = %q, want 25:01:01", got)
	}
}

func TestUUID(t *testing.T) {
	for _, key := range []string{"123e4567-e89b-12d3-a456-426614174000", "123E4567-E89B-12D3-A456-426614174000"} {
		if !uuid(key) {
			t.Errorf("uuid(%q) = false", key)
		}
	}
	for _, key := range []string{"", "not-a-uuid", "123e4567-e89b-12d3-a456-42661417400z"} {
		if uuid(key) {
			t.Errorf("uuid(%q) = true", key)
		}
	}
}
