//go:build linux

package port

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getProcessInfo(pid int) ProcessInfo {
	var name, cmdline string
	ppid := 0

	if data, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid)); err == nil {
		name = strings.TrimSpace(string(data))
	}
	if data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid)); err == nil {
		cmdline = strings.ReplaceAll(string(data), "\x00", " ")
	}
	if data, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid)); err == nil {
		ppid = linuxStatusPPID(string(data))
	}
	return ProcessInfo{PID: pid, PPID: ppid, Name: name, Cmdline: strings.TrimSpace(cmdline)}
}

func linuxStatusPPID(status string) int {
	for _, line := range strings.Split(status, "\n") {
		if !strings.HasPrefix(line, "PPid:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return 0
		}
		ppid, _ := strconv.Atoi(fields[1])
		return ppid
	}
	return 0
}
