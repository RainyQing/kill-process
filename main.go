package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	portutil "killProcess/internal/port"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("请输入要查询的端口号 (输入 q 退出): ")
		scanner.Scan()

		input := strings.TrimSpace(scanner.Text())
		if input == "q" || input == "Q" {
			fmt.Println("已退出。")
			return
		}

		port, err := portutil.ParsePort(input)
		if err != nil {
			fmt.Printf("错误: %v\n\n", err)
			continue
		}

		result, err := portutil.Lookup(port)
		if err != nil {
			fmt.Printf("查询失败，请重新输入端口号重试\n\n")
			continue
		}
		if !result.Found {
			fmt.Printf("端口 %d 未被占用。\n\n", port)
			continue
		}

		childInfo := result.Process
		fmt.Printf("\n端口 %d 被以下进程占用:\n", port)
		fmt.Printf("   PID: %d\n", childInfo.PID)
		fmt.Printf("   名称: %s\n", childInfo.Name)
		if childInfo.Cmdline != "" {
			fmt.Printf("   命令/路径: %s\n", childInfo.Cmdline)
		}
		if result.HasParent {
			fmt.Printf("   父 PID: %d", result.Parent.PID)
			if result.Parent.Name != "" && result.Parent.Name != "unknown" {
				fmt.Printf(" (%s)", result.Parent.Name)
			}
			fmt.Println()
		}

		fmt.Print("\n如何终止？\n")
		fmt.Printf("  [1] 仅终止占用端口的进程 (PID=%d)\n", childInfo.PID)
		if result.HasParent {
			fmt.Printf("  [2] 终止整个进程树（包括父进程 PID=%d）\n", result.Parent.PID)
		}
		fmt.Print("  [3] 取消\n")

		prompt := "请选择 (1"
		if result.HasParent {
			prompt += "/2"
		}
		prompt += "/3): "
		fmt.Print(prompt)

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			if err := portutil.KillProcess(childInfo.PID); err != nil {
				fmt.Printf("终止 PID %d 失败: %v\n", childInfo.PID, err)
			} else {
				fmt.Printf("PID %d 已终止。\n", childInfo.PID)
			}
		case "2":
			if !result.HasParent {
				fmt.Println("无效选项。")
				continue
			}
			if err := portutil.KillProcessTree(result.Parent.PID); err != nil {
				fmt.Printf("终止父进程树 PID %d 失败: %v\n", result.Parent.PID, err)
			} else {
				fmt.Printf("父进程 PID %d 及其子进程已终止。\n", result.Parent.PID)
			}
		case "3":
			fmt.Println("操作已取消。")
		default:
			fmt.Println("无效输入，操作已取消。")
		}
		fmt.Println()
	}
}
