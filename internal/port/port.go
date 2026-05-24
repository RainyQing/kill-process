package port

import (
	"fmt"
	"strconv"
)

type ProcessInfo struct {
	PID     int
	PPID    int
	Name    string
	Cmdline string
}

type LookupResult struct {
	Port      int
	Found     bool
	Process   ProcessInfo
	Parent    ProcessInfo
	HasParent bool
}

func ParsePort(input string) (int, error) {
	port, err := strconv.Atoi(input)
	if err != nil || port <= 0 || port > 65535 {
		return 0, fmt.Errorf("请输入有效的端口号（1-65535）")
	}
	return port, nil
}

func Lookup(port int) (LookupResult, error) {
	pid, found, err := findProcessByPort(port)
	if err != nil {
		return LookupResult{Port: port}, err
	}
	if !found {
		return LookupResult{Port: port}, nil
	}

	process := getProcessInfo(pid)
	result := LookupResult{
		Port:    port,
		Found:   true,
		Process: process,
	}

	if CanKillParent(process.PID, process.PPID) {
		result.Parent = getProcessInfo(process.PPID)
		result.HasParent = true
	}

	return result, nil
}

func CanKillParent(pid, ppid int) bool {
	return ppid != pid && !isProtectedPID(ppid)
}
