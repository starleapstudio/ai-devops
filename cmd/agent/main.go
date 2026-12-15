package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "version":
		fmt.Println("ai-devops-agent skeleton 0.0.0")
	case "register", "run":
		fmt.Fprintf(os.Stderr, "agent %s: 尚未实现（Phase 0 脚手架占位）。请参阅 docs/agent-install.md\n", os.Args[1])
		os.Exit(2)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`ai-devops-agent — 自托管管道执行 Agent（脚手架）

用法:
  agent version
  agent register --url <API> --token <TOKEN> --name <NAME> [--labels a,b]
  agent run

安装与注册说明见仓库 docs/agent-install.md。
Compose 默认不启动本进程；可选: docker compose --profile demo up`)
}
