package cmd

import (
	"os"
	"testing"

	"github.com/derethil/mise/internal/config"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "mise-cmd-test")
	if err != nil {
		panic(err)
	}

	config.ConfigDir = dir
	code := m.Run()

	_ = os.RemoveAll(dir)
	os.Exit(code)
}
