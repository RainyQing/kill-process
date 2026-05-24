//go:build windows

package port

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

func findProcessByPort(port int) (int, bool, error) {
	cmd := exec.Command("netstat", "-ano", "-p", "tcp")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return 0, false, err
	}

	for _, line := range strings.Split(string(out), "\n") {
		pid, ok := parseWindowsNetstatLine(line, port)
		if ok {
			return pid, true, nil
		}
	}
	return 0, false, nil
}

func parseWindowsNetstatLine(line string, port int) (int, bool) {
	fields := strings.Fields(line)
	if len(fields) < 5 || !strings.EqualFold(fields[0], "TCP") {
		return 0, false
	}
	if !strings.EqualFold(fields[3], "LISTENING") {
		return 0, false
	}
	if !addressHasPort(fields[1], port) {
		return 0, false
	}

	pid, err := strconv.Atoi(fields[len(fields)-1])
	if err != nil {
		return 0, false
	}
	return pid, true
}

func addressHasPort(address string, port int) bool {
	return strings.HasSuffix(strings.TrimSpace(address), fmt.Sprintf(":%d", port))
}
