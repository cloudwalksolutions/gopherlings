package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestRange(t *testing.T) {
	output := captureOutput(main)
	for _, want := range []string{"1", "2", "3"} {
		if !strings.Contains(output, want) {
			t.Errorf("Expected output to contain %q, got: %q", want, output)
		}
	}
}

func captureOutput(f func()) string {
	r, w, _ := os.Pipe()
	old := os.Stdout
	os.Stdout = w
	f()
	w.Close()
	os.Stdout = old

	var buf strings.Builder
	io.Copy(&buf, r)
	return buf.String()
}
