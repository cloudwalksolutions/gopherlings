package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestGreet(t *testing.T) {
	output := captureOutput(main)
	if !strings.Contains(output, "Hello, Gopher") {
		t.Errorf("Expected output to contain 'Hello, Gopher', got: %q", output)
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
