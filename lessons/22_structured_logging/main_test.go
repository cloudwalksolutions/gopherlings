package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func Test22StructuredLogging(t *testing.T) {
	output := captureOutput(main)
	if !strings.Contains(output, "Hello") {
		t.Errorf("Expected output to include 'Hello', got: %s", output)
	}
}

// captureOutput runs a function and returns everything it printed to stdout.
func captureOutput(f func()) string {
	r, w, _ := os.Pipe()
	stdout := os.Stdout
	os.Stdout = w

	f()

	w.Close()
	var buf strings.Builder
	io.Copy(&buf, r)
	os.Stdout = stdout

	return buf.String()
}
