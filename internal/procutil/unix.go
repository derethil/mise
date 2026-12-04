//go:build unix

package procutil

import (
	"errors"
	"log/slog"
	"os/exec"
	"syscall"
	"time"
)

func StopOnCancel(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return Stop(cmd) }
}

func Stop(cmd *exec.Cmd) error {
	pid := cmd.Process.Pid

	err := syscall.Kill(-pid, syscall.SIGTERM)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}

	go func() {
		time.Sleep(5 * time.Second)
		if err := syscall.Kill(-pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
			slog.Warn("could not force-stop process group", slog.Int("pid", pid), slog.Any("error", err))
		}
	}()

	return nil
}
