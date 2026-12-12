package main

import (
	"strings"
	"testing"
)

func TestBuildRowsRejectsLargeTable(t *testing.T) {
	_, err := BuildRows(0, 10001, 1)
	if err == nil {
		t.Fatal("expected row limit error")
	}
	if !strings.Contains(err.Error(), "maximum") {
		t.Fatalf("unexpected error: %v", err)
	}
}
