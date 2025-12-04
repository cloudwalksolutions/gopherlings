package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestHello(t *testing.T) {
	output := strings.ToLower(captureOutput(main))
	containsHello := strings.Contains(output, "hello")
	containsWorld := strings.Contains(output, "world")

	if !containsHello || !containsWorld {
		t.Errorf("Expected output to contain 'hello' and 'world', got: %q", output)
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
