//go:build darwin

package port

import (
	"os/exec"
	"strconv"
	"strings"
)

func getProcessInfo(pid int) ProcessInfo {
	cmd := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "ppid=,comm=,args=")
	out, err := cmd.Output()
	if err != nil {
		return ProcessInfo{PID: pid, Name: "unknown"}
	}

	fields := strings.Fields(strings.TrimSpace(string(out)))
	if len(fields) < 3 {
		return ProcessInfo{PID: pid, Name: "unknown"}
	}

	ppid, _ := strconv.Atoi(fields[0])
	return ProcessInfo{
		PID:     pid,
		PPID:    ppid,
		Name:    fields[1],
		Cmdline: strings.Join(fields[2:], " "),
	}
}
