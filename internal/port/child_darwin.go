//go:build darwin

package port

import (
	"os/exec"
	"strconv"
	"strings"
)

func childPIDsPlatform(parentPID int) []int {
	cmd := exec.Command("ps", "-axo", "pid=,ppid=")
	out, err := cmd.Output()
	if err != nil {
		return nil
	}

	var children []int
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		pid, pidErr := strconv.Atoi(fields[0])
		ppid, ppidErr := strconv.Atoi(fields[1])
		if pidErr == nil && ppidErr == nil && ppid == parentPID {
			children = append(children, pid)
		}
	}
	return children
}
