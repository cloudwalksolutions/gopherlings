package tui_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestTUIModel(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "TUI Model Suite")
}
