# Kill Process

一个用于查询并终止占用 TCP 端口进程的小工具，提供命令行版（CLI）和桌面界面版（GUI）。

## 功能

- 输入端口号，查询该端口是否被 TCP LISTEN 进程占用
- 展示 PID、进程名称、命令/路径、父进程
- 支持终止占用端口的进程
- 支持终止父进程树（进程树模式）
- 支持 Windows、Linux、macOS

## 项目结构

```text
.
├── main.go                     # 命令行入口
├── cmd/kill-process-gui        # GUI 入口 + 主题 + 图标
│   ├── main.go                 # GUI 主界面
│   ├── theme.go                # 自定义配色主题
│   └── icon.go                 # 嵌入式应用图标
└── internal/port               # CLI 和 GUI 共用的端口/进程逻辑
    ├── port.go                 # 数据结构 + 公共 API
    ├── kill.go                 # 通用终止逻辑
    ├── kill_windows.go         # Windows 终止实现
    ├── kill_unix.go            # Unix 终止实现
    ├── detect_windows.go       # Windows 端口检测（netstat）
    ├── detect_linux.go         # Linux 端口检测（ss）
    ├── detect_darwin.go        # macOS 端口检测（lsof）
    ├── process_windows.go      # Windows 进程信息
    ├── process_linux.go        # Linux 进程信息
    ├── process_darwin.go       # macOS 进程信息
    ├── child_linux.go          # Linux 子进程查找
    └── child_darwin.go         # macOS 子进程查找
```

## 编译

### 命令行版（跨平台交叉编译）

```bash
# Windows
go build -trimpath -ldflags="-s -w" -o dist/kill-process-cli-windows.exe .

# Linux
GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/kill-process-cli-linux-amd64 .
GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/kill-process-cli-linux-arm64 .

# macOS
GOOS=darwin  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/kill-process-cli-darwin-amd64 .
GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/kill-process-cli-darwin-arm64 .
```

### GUI 版

GUI 版使用 [Fyne](https://fyne.io/) 框架，需要在目标系统本机编译（CGO + 系统图形库依赖）。

```bash
# Windows（隐藏控制台窗口）
go build -trimpath -ldflags="-H=windowsgui -s -w" -o dist/kill-process-gui-windows.exe ./cmd/kill-process-gui

# Linux 本机
go build -trimpath -ldflags="-s -w" -o dist/kill-process-gui-linux ./cmd/kill-process-gui

# macOS 本机
go build -trimpath -ldflags="-s -w" -o dist/kill-process-gui-darwin ./cmd/kill-process-gui
```

## 使用

### 命令行版

```bash
./kill-process-cli
```

交互流程：
1. 输入端口号进行查询
2. 选择终止模式（单个进程 / 进程树 / 取消）
3. 输入 `q` 退出，查询失败后自动提示重新输入

### GUI 版

```bash
./kill-process-gui
```

界面功能：
- 顶部输入端口号，点击「查询」或按回车
- 左侧显示占用进程列表
- 右侧显示进程详细信息
- 底部「终止进程」或「终止进程树」按钮执行操作

## 权限说明

- Linux/macOS：终止其他用户或系统进程可能需要 `sudo`
- Windows：终止系统进程需要以管理员身份运行

## 技术栈

- Go 1.24+
- GUI 框架：[Fyne v2](https://fyne.io/)
- 无其他外部依赖
