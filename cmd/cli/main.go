package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	ilog "inspection-war-game/internal/log"
)

var (
	inspectionType string
	duration       int
	seed           int64
	outputFormat   string
	outputPath     string
)

func main() {
	// Initialize logger with INFO level
	if err := ilog.Init(ilog.INFO); err != nil {
		fmt.Fprintln(os.Stderr, "Failed to initialize logger:", err)
		os.Exit(1)
	}
	defer ilog.Close()

	rootCmd := &cobra.Command{
		Use:   "inspection-war-game",
		Short: "评审检查场景沙盘推演器",
		Long: `以检查官视角模拟等级评审/飞检现场，
生成最可能被遗漏的条款清单和优先整改建议，
供信息科和医务科演练使用。

支持检查类型：
  - 等级评审：模拟等级医院评审现场检查
  - 飞检：模拟飞行检查现场检查`,
	}

	// 全局flags
	rootCmd.PersistentFlags().StringVarP(&inspectionType, "type", "t", "等级评审", "检查类型：等级评审/飞检")
	rootCmd.PersistentFlags().IntVarP(&duration, "duration", "d", 120, "时间限制（分钟）")
	rootCmd.PersistentFlags().Int64VarP(&seed, "seed", "s", 0, "随机种子（0=随机）")
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "format", "f", "text", "输出格式：text/json/html")
	rootCmd.PersistentFlags().StringVarP(&outputPath, "output", "o", "", "输出文件路径（可选）")

	rootCmd.AddCommand(simulateCmd)
	rootCmd.AddCommand(reportCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(serveCmd)

	ilog.Info("inspection-war-game CLI started")

	if err := rootCmd.Execute(); err != nil {
		ilog.Error("Command execution failed: %v", err)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
