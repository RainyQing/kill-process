//go:build linux || darwin

package port

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func killProcess(pid int) error {
	return runKillCommand(exec.Command("kill", "-9", strconv.Itoa(pid)))
}

func killProcessTree(pid int) error {
	pids := collectProcessTree(pid)
	var errs []string
	for i := len(pids) - 1; i >= 0; i-- {
		if err := KillProcess(pids[i]); err != nil {
			errs = append(errs, fmt.Sprintf("PID %d: %v", pids[i], err))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

func collectProcessTree(rootPID int) []int {
	visited := make(map[int]bool)
	var pids []int

	var walk func(int)
	walk = func(pid int) {
		if visited[pid] {
			return
		}
		visited[pid] = true
		pids = append(pids, pid)
		for _, childPID := range childPIDs(pid) {
			walk(childPID)
		}
	}

	walk(rootPID)
	return pids
}

func childPIDs(parentPID int) []int {
	return childPIDsPlatform(parentPID)
}
