//go:build linux

package port

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func findProcessByPort(port int) (int, bool, error) {
	pid, found, err := findProcessByPortWithLsof(port)
	if err == nil || found {
		return pid, found, err
	}
	return findProcessByPortWithSS(port)
}

func findProcessByPortWithLsof(port int) (int, bool, error) {
	cmd := exec.Command("lsof", "-n", "-P", "-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN")
	out, err := cmd.Output()
	if err != nil {
		return 0, false, err
	}

	for _, line := range strings.Split(string(out), "\n")[1:] {
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			pid, err := strconv.Atoi(fields[1])
			if err == nil {
				return pid, true, nil
			}
		}
	}
	return 0, false, nil
}

func findProcessByPortWithSS(port int) (int, bool, error) {
	cmd := exec.Command("ss", "-ltnp")
	out, err := cmd.Output()
	if err != nil {
		return 0, false, err
	}

	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 || !strings.EqualFold(fields[0], "LISTEN") {
			continue
		}
		if !addressHasPort(fields[3], port) {
			continue
		}
		if pid, ok := extractSSPID(line); ok {
			return pid, true, nil
		}
	}
	return 0, false, nil
}

func extractSSPID(line string) (int, bool) {
	const marker = "pid="
	idx := strings.Index(line, marker)
	if idx < 0 {
		return 0, false
	}

	start := idx + len(marker)
	end := start
	for end < len(line) && line[end] >= '0' && line[end] <= '9' {
		end++
	}
	if start == end {
		return 0, false
	}

	pid, err := strconv.Atoi(line[start:end])
	return pid, err == nil
}

func addressHasPort(address string, port int) bool {
	return strings.HasSuffix(strings.TrimSpace(address), fmt.Sprintf(":%d", port))
}
