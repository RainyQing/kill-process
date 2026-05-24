//go:build linux

package port

import (
	"fmt"
	"os"
	"strconv"
)

func childPIDsPlatform(parentPID int) []int {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}

	var children []int
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		data, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
		if err != nil {
			continue
		}
		if linuxStatusPPID(string(data)) == parentPID {
			children = append(children, pid)
		}
	}
	return children
}
