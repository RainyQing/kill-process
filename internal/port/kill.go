package port

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func KillProcess(pid int) error {
	if isProtectedPID(pid) {
		return fmt.Errorf("拒绝终止系统关键 PID %d", pid)
	}
	return killProcess(pid)
}

func KillProcessTree(pid int) error {
	if isProtectedPID(pid) {
		return fmt.Errorf("拒绝终止系统关键 PID %d", pid)
	}
	return killProcessTree(pid)
}

func runKillCommand(cmd *exec.Cmd) error {
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}

	errStr := err.Error() + "\n" + string(out)
	if runtime.GOOS == "windows" {
		if strings.Contains(errStr, "拒绝访问") || strings.Contains(errStr, "Access is denied") {
			return fmt.Errorf("权限不足，请以管理员身份运行本程序")
		}
	} else if strings.Contains(errStr, "Operation not permitted") || strings.Contains(errStr, "Permission denied") {
		return fmt.Errorf("权限不足，请使用 sudo 运行本程序")
	}
	if strings.TrimSpace(string(out)) != "" {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return err
}

func isProtectedPID(pid int) bool {
	if pid <= 0 {
		return true
	}
	if runtime.GOOS == "windows" {
		return pid <= 4
	}
	return pid <= 1
}
