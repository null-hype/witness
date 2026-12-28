package main

import (
	"encoding/json"
	"testing"
)

// Editors need an empty list, not null, to clear a file's last finding.
func TestNoFindingsIsAnEmptyList(t *testing.T) {
	b, err := json.Marshal(diagnostics("/p/a.go", "x\n", Run{Version: 1}))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "[]" {
		t.Fatalf("got %s, want []", b)
	}
}
