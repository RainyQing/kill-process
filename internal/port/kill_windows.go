//go:build windows

package port

import (
	"os/exec"
	"strconv"
	"syscall"
)

func newWindowsCmd(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}

func killProcess(pid int) error {
	return runKillCommand(newWindowsCmd("taskkill", "/pid", strconv.Itoa(pid), "/f"))
}

func killProcessTree(pid int) error {
	return runKillCommand(newWindowsCmd("taskkill", "/pid", strconv.Itoa(pid), "/f", "/t"))
}
