//go:build windows

package procutil

import (
	"errors"
	"os"
	"os/exec"
)

func StopOnCancel(cmd *exec.Cmd) {
	cmd.Cancel = func() error { return Stop(cmd) }
}

func Stop(cmd *exec.Cmd) error {
	err := cmd.Process.Kill()
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}
