package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "启动Web服务",
	Long: `启动Web服务，提供图形界面和API接口。

示例：
  inspection-war-game serve
  inspection-war-game serve --port 8080`,
	Run: func(cmd *cobra.Command, args []string) {
		runServe()
	},
}

// Serve flags
var (
	servePort string
)

func init() {
	serveCmd.Flags().StringVarP(&servePort, "port", "p", "8080", "Web服务端口")
}

func runServe() {
	// Check if web directory exists
	if _, err := os.Stat("web"); err != nil {
		if _, err := os.Stat("../web"); err == nil {
			// Running from cmd/cli directory, use parent
			if err := os.Chdir(".."); err != nil {
				fmt.Fprintf(os.Stderr, "错误: 无法切换到项目根目录: %v\n", err)
				os.Exit(1)
			}
		} else {
			fmt.Fprintln(os.Stderr, "错误: web目录不存在，请确保在项目根目录运行")
			os.Exit(1)
		}
	}

	// This will be handled by cmd/web/main.go
	// For now, we just print a message
	fmt.Printf(`
╔════════════════════════════════════════════════════════════╗
║          评审检查场景沙盘推演器 - Web服务                    ║
╠════════════════════════════════════════════════════════════╣
║  请使用以下命令启动Web服务:                                  ║
║                                                            ║
║    go run ./cmd/web                                        ║
║                                                            ║
║  或构建后运行:                                              ║
║                                                            ║
║    go build -o inspection-war-game-web.exe ./cmd/web      ║
║    ./inspection-war-game-web.exe serve --port %s            ║
║                                                            ║
╚════════════════════════════════════════════════════════════╝
`, servePort)
}
