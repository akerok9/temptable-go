package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestToFahrenheit(t *testing.T) {
	cases := []struct {
		celsius    int
		fahrenheit float64
	}{
		{-40, -40},
		{0, 32},
		{37, 98.6},
		{100, 212},
	}
	for _, tc := range cases {
		if got := Round1(ToFahrenheit(tc.celsius)); got != tc.fahrenheit {
			t.Fatalf("ToFahrenheit(%d) = %.1f, want %.1f", tc.celsius, got, tc.fahrenheit)
		}
	}
}

func TestBuildRows(t *testing.T) {
	rows, err := BuildRows(0, 20, 10)
	if err != nil {
		t.Fatalf("BuildRows returned error: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("len(rows) = %d, want 3", len(rows))
	}
	if rows[1].Celsius != 10 || rows[1].Fahrenheit != 50 {
		t.Fatalf("unexpected middle row: %+v", rows[1])
	}
}

func TestBuildRowsRejectsInvalidInput(t *testing.T) {
	if _, err := BuildRows(0, 10, 0); err == nil {
		t.Fatal("expected error for zero step")
	}
	if _, err := BuildRows(10, 0, 1); err == nil {
		t.Fatal("expected error for inverted range")
	}
}

func TestWriteTable(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteTable(&buf, []Row{{Celsius: 0, Fahrenheit: 32}, {Celsius: 10, Fahrenheit: 50}}); err != nil {
		t.Fatalf("WriteTable returned error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "Celsius") || !strings.Contains(out, "32.0") {
		t.Fatalf("unexpected table output:\n%s", out)
	}
}

func TestRun(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := run([]string{"--from", "0", "--to", "20", "--step", "10"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("run returned %d, stderr: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "20") {
		t.Fatalf("output missing endpoint:\n%s", out.String())
	}
}

func TestRunRejectsZeroStep(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := run([]string{"--step", "0"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("run returned %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "step must") {
		t.Fatalf("stderr = %q", errOut.String())
	}
}
