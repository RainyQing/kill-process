//go:build darwin

package port

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func findProcessByPort(port int) (int, bool, error) {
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

func addressHasPort(address string, port int) bool {
	return strings.HasSuffix(strings.TrimSpace(address), fmt.Sprintf(":%d", port))
}
