package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// ProcessInfo 存储进程信息
type ProcessInfo struct {
	PID     int
	PPID    int
	Name    string
	Cmdline string
}

func main() {
	fmt.Print("请输入要查询的端口号: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	portStr := strings.TrimSpace(scanner.Text())

	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 || port > 65535 {
		fmt.Println("❌ 错误: 请输入有效的端口号（1-65535）")
		os.Exit(1)
	}

	var pid int
	var found bool

	switch runtime.GOOS {
	case "windows":
		pid, found = checkPortWindows(port)
	case "linux", "darwin":
		pid, found = checkPortUnix(port)
	default:
		fmt.Printf("❌ 不支持的操作系统: %s\n", runtime.GOOS)
		os.Exit(1)
	}

	if !found {
		fmt.Printf("✅ 端口 %d 未被占用。\n", port)
		return
	}

	// 获取子进程（占用端口的）信息
	childInfo := getProcessInfo(pid)

	fmt.Printf("\n🔍 端口 %d 被以下进程占用:\n", port)
	fmt.Printf("   PID: %d\n", childInfo.PID)
	fmt.Printf("   名称: %s\n", childInfo.Name)
	if childInfo.Cmdline != "" {
		fmt.Printf("   命令/路径: %s\n", childInfo.Cmdline)
	}

	// 显示父进程（跳过系统关键进程）
	var showParentOption bool
	if childInfo.PPID > 1 && childInfo.PPID != childInfo.PID {
		fmt.Printf("   父 PID: %d", childInfo.PPID)
		parentInfo := getProcessInfo(childInfo.PPID)
		if parentInfo.Name != "" && parentInfo.Name != "unknown" {
			fmt.Printf(" (%s)", parentInfo.Name)
		}
		fmt.Println()
		showParentOption = true
	}

	// 交互选择
	fmt.Print("\n❓ 如何终止？\n")
	fmt.Printf("  [1] 仅终止占用端口的进程 (PID=%d)\n", childInfo.PID)
	if showParentOption {
		fmt.Printf("  [2] 终止整个进程树（包括父进程 PID=%d）\n", childInfo.PPID)
	}
	fmt.Print("  [3] 取消\n")
	prompt := "请选择 (1"
	if showParentOption {
		prompt += "/2"
	}
	prompt += "/3): "
	fmt.Print(prompt)

	scanner.Scan()
	choice := strings.TrimSpace(scanner.Text())

	switch choice {
	case "1":
		if err := safeKill(childInfo.PID); err != nil {
			fmt.Printf("❌ 终止 PID %d 失败: %v\n", childInfo.PID, err)
		} else {
			fmt.Printf("✅ PID %d 已终止。\n", childInfo.PID)
		}
	case "2":
		if !showParentOption {
			fmt.Println("❌ 无效选项。")
			return
		}
		// 先 kill 子，再 kill 父（避免父立刻重启）
		if err := safeKill(childInfo.PID); err != nil {
			fmt.Printf("⚠️  子进程终止失败，但仍尝试终止父进程...\n")
		}
		if err := safeKill(childInfo.PPID); err != nil {
			fmt.Printf("❌ 终止父进程 PID %d 失败: %v\n", childInfo.PPID, err)
		} else {
			fmt.Printf("✅ 父进程 PID %d 及其子进程已终止。\n", childInfo.PPID)
		}
	case "3":
		fmt.Println("ℹ️ 操作已取消。")
	default:
		fmt.Println("⚠️ 无效输入，操作已取消。")
	}
}

// === 平台相关：端口检测 ===

func checkPortWindows(port int) (int, bool) {
	cmd := exec.Command("netstat", "-ano")
	out, err := cmd.Output()
	if err != nil {
		return 0, false
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, fmt.Sprintf(":%d", port)) && strings.Contains(line, "LISTENING") {
			fields := strings.Fields(line)
			if len(fields) >= 5 {
				if pid, err := strconv.Atoi(fields[4]); err == nil {
					return pid, true
				}
			}
		}
	}
	return 0, false
}

func checkPortUnix(port int) (int, bool) {
	cmd := exec.Command("lsof", "-i", fmt.Sprintf(":%d", port), "-sTCP:LISTEN", "-n", "-P")
	out, _ := cmd.Output()
	lines := strings.Split(string(out), "\n")
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			if pid, err := strconv.Atoi(fields[1]); err == nil {
				return pid, true
			}
		}
	}
	return 0, false
}

// === 平台相关：获取进程信息 ===

func getProcessInfo(pid int) ProcessInfo {
	switch runtime.GOOS {
	case "windows":
		return getProcessInfoWindows(pid)
	case "linux":
		return getProcessInfoLinux(pid)
	case "darwin":
		return getProcessInfoDarwin(pid)
	default:
		return ProcessInfo{PID: pid, Name: "unknown"}
	}
}

//
//func getProcessInfoWindows(pid int) ProcessInfo {
//	name, cmdline, ppid := "unknown", "", 0
//
//	// 使用 wmic 获取详细信息
//	wmicCmd := exec.Command("wmic", "process", "where", fmt.Sprintf("ProcessId=%d", pid), "get", "Name,ParentProcessId,CommandLine", "/format:list")
//	if out, err := wmicCmd.Output(); err == nil {
//		for _, line := range strings.Split(string(out), "\n") {
//			line = strings.TrimSpace(line)
//			if strings.HasPrefix(line, "Name=") {
//				name = strings.TrimPrefix(line, "Name=")
//			} else if strings.HasPrefix(line, "CommandLine=") {
//				cmdline = strings.TrimPrefix(line, "CommandLine=")
//			} else if strings.HasPrefix(line, "ParentProcessId=") {
//				if v, e := strconv.Atoi(strings.TrimPrefix(line, "ParentProcessId=")); e == nil {
//					ppid = v
//				}
//			}
//		}
//	}
//
//	// 如果 cmdline 仍为空，尝试用 Windows API 获取路径
//	if cmdline == "" {
//		hProcess, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
//		if err == nil {
//			defer windows.CloseHandle(hProcess)
//			buf := make([]uint16, windows.MAX_PATH)
//			size := uint32(len(buf))
//			if err := windows.QueryFullProcessImageName(hProcess, 0, &buf[0], &size); err == nil {
//				cmdline = windows.UTF16ToString(buf[:size])
//			}
//		}
//	}
//
//	return ProcessInfo{PID: pid, PPID: ppid, Name: name, Cmdline: cmdline}
//}

func getProcessInfoWindows(pid int) ProcessInfo {
	name, cmdline, ppid := "unknown", "", 0

	// 使用 wmic 获取进程详细信息
	cmd := exec.Command("wmic", "process", "where", fmt.Sprintf("ProcessId=%d", pid), "get", "Name,ParentProcessId,CommandLine", "/format:list")
	output, err := cmd.Output()
	if err != nil {
		// 如果 wmic 失败，尝试 tasklist（但 tasklist 无法获取 cmdline）
		return ProcessInfo{PID: pid, Name: "unknown"}
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Name=") {
			name = strings.TrimPrefix(line, "Name=")
		} else if strings.HasPrefix(line, "CommandLine=") {
			cmdline = strings.TrimPrefix(line, "CommandLine=")
			// 清理可能的多余引号或空格
			cmdline = strings.TrimSpace(cmdline)
		} else if strings.HasPrefix(line, "ParentProcessId=") {
			if val, err := strconv.Atoi(strings.TrimPrefix(line, "ParentProcessId=")); err == nil {
				ppid = val
			}
		}
	}

	// 如果 cmdline 为空，尝试用 tasklist 获取可执行文件名（备用）
	if cmdline == "" {
		taskCmd := exec.Command("tasklist", "/fi", fmt.Sprintf("PID eq %d", pid), "/fo", "csv", "/nh")
		if out, err := taskCmd.Output(); err == nil {
			csvLine := strings.TrimSpace(string(out))
			if csvLine != "" && !strings.Contains(csvLine, "INFO:") {
				fields := strings.Split(csvLine, "\",\"")
				if len(fields) >= 1 {
					exeName := strings.Trim(fields[0], "\"")
					cmdline = exeName
				}
			}
		}
	}

	return ProcessInfo{
		PID:     pid,
		PPID:    ppid,
		Name:    name,
		Cmdline: cmdline,
	}
}

func getProcessInfoLinux(pid int) ProcessInfo {
	var name, cmdline string
	ppid := 0

	if data, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid)); err == nil {
		name = strings.TrimSpace(string(data))
	}
	if data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid)); err == nil {
		cmdline = strings.ReplaceAll(string(data), "\x00", " ")
	}
	if data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)); err == nil {
		fields := strings.Fields(string(data))
		if len(fields) >= 4 {
			if p, e := strconv.Atoi(fields[3]); e == nil {
				ppid = p
			}
		}
	}
	return ProcessInfo{PID: pid, PPID: ppid, Name: name, Cmdline: strings.TrimSpace(cmdline)}
}

func getProcessInfoDarwin(pid int) ProcessInfo {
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

// === 安全 Kill（带权限提示）===

func safeKill(pid int) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("taskkill", "/pid", strconv.Itoa(pid), "/f")
	case "linux", "darwin":
		cmd = exec.Command("kill", "-9", strconv.Itoa(pid))
	default:
		return fmt.Errorf("不支持的操作系统")
	}

	err := cmd.Run()
	if err != nil {
		// 权限不足提示
		errStr := err.Error()
		if runtime.GOOS == "windows" {
			if strings.Contains(errStr, "拒绝访问") || strings.Contains(errStr, "Access is denied") {
				return fmt.Errorf("权限不足，请以管理员身份运行本程序")
			}
		} else {
			if strings.Contains(errStr, "Operation not permitted") ||
				strings.Contains(errStr, "Permission denied") {
				return fmt.Errorf("权限不足，请使用 sudo 运行本程序")
			}
		}
	}
	return err
}
