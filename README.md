# Kill-process[]() — 快速查找并终止占用端口的进程（跨平台）

> 🔥 一键释放被占用的端口！支持 Windows / Linux / macOS，可选择终止单个进程或整个进程树。

[![Go](https://img.shields.io/badge/Go-1.20%2B-blue?logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Win%20%7C%20Linux%20%7C%20macOS-orange)]()

---

## 🌟 功能亮点

- 🔍 **自动检测**指定 TCP 端口是否被占用
- 🖥️ **跨平台支持**：Windows、Linux、macOS
- 📋 显示占用进程的：
    - PID（进程 ID）
    - 进程名称
    - 完整命令行或可执行路径
    - 父进程 PID（PPID）及名称（如非系统进程）
- ⚡ **两种终止模式**：
    - 仅终止占用端口的子进程
    - 终止整个进程树（防止守护进程自动重启）
- 🔐 智能提示权限不足（自动建议 `sudo` 或“以管理员身份运行”）

---

## 🚀 快速开始

### 1. 安装 Go（如未安装）

请确保已安装 [Go 1.20+](https://golang.org/dl/)

### 2. 克隆并运行

```bash
git clone https://github.com/your-username/portkiller.git
cd portkiller
go run main.go
```
💡 提示：

Linux/macOS：若需终止系统或 root 进程，请使用 sudo go run main.go

Windows：请以管理员身份运行终端后再执行

### 3. 构建可执行文件（可选）
```bash
   编辑
# 当前平台
go build -o portkiller

# 或指定平台（例如构建 Windows 版）
GOOS=windows GOARCH=amd64 go build -o portkiller.exe
```
🖼️ **使用示例**

Linux / macOS
```text
请输入要查询的端口号: 8080

🔍 端口 8080 被以下进程占用:
PID: 12345
名称: node
命令/路径: /usr/bin/node /app/server.js
父 PID: 12340 (pm2)

❓ 如何终止？
[1] 仅终止占用端口的进程 (PID=12345)
[2] 终止整个进程树（包括父进程 PID=12340）
[3] 取消
请选择 (1/2/3): 2
✅ 父进程 PID 12340 及其子进程已终止。
```

**Windows（管理员终端）**

```text
请输入要查询的端口号: 3000

🔍 端口 3000 被以下进程占用:
PID: 5678
名称: vite.exe
命令/路径: C:\Users\...\node_modules\vite\bin\vite.js
父 PID: 5670 (cmd.exe)

❓ 如何终止？
[1] 仅终止占用端口的进程 (PID=5678)
[2] 终止整个进程树（包括父进程 PID=5670）
[3] 取消
请选择 (1/2/3): 1
✅ PID 5678 已终止。
```

### ⚠️ 注意事项

* **不要随意终止系统进程**（如 PID=1、svchost.exe、systemd 等），可能导致系统不稳定。
* 若进程由 Docker、systemd、PM2、IDE 等管理，建议优先使用其原生命令停止服务（如 docker stop），而非直接 kill。
* 本工具仅处理 TCP LISTEN 状态的端口。

### 🤝 贡献指南
欢迎提交 Issue 或 Pull Request！

请遵循以下步骤：

* Fork 本仓库
* 创建你的特性分支 (git checkout -b feature/your-feature)
* 提交代码 (git commit -am 'Add some feature')
* 推送到分支 (git push origin feature/your-feature)
* 创建 Pull Request

代码风格：遵循 Go 官方规范（gofmt + golint）

### 📄 许可证
本项目采用 MIT 许可证 —— 免费用于个人及商业项目。

### 🙌 致谢
* 使用 golang.org/x/sys 获取 Windows 进程路径
* 灵感来源于日常开发中频繁的端口冲突 😅

Made with ❤️ in Go | Report a Bug | Request a Feature

---

### 🔧 使用前请修改

在发布前，请将以下内容替换为你的实际信息：

- `your-username` → 你的 GitHub 用户名（出现 3 次）
- 可选：添加项目截图（在 `assets/` 目录下放图，然后在 README 中引用）
- 可选：添加你的 GitHub 头像或项目 Logo

---

### 📦 建议的项目结构
portkiller/
├── main.go
├── README.md
├── LICENSE
└── go.mod


运行 `go mod init github.com/your-username/portkiller` 自动生成 `go.mod`。

