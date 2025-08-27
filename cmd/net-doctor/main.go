package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/HelloAnner/net-doctor/internal/config"
	"github.com/HelloAnner/net-doctor/internal/logger"
	"github.com/HelloAnner/net-doctor/internal/scheduler"
	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
)

var (
	cfgFile string
	rootCmd = &cobra.Command{
		Use:   "net-doctor",
		Short: "网络诊断工具 - 面向应用的网络长期监控与诊断",
		Long: `Net-Doctor 是一个面向应用的网络长期监控与诊断工具。

它能够模拟真实应用场景，对网络连接进行长时间的监控和压力测试，
帮助诊断难以复现的网络疑难杂症，如空闲连接超时、瞬间抖动等。

使用示例:
  开箱即用: net-doctor 10.20.30.40:3306
  使用配置: net-doctor --config /path/to/config.yaml
  获取帮助: net-doctor --help`,
		Args: cobra.MaximumNArgs(1),
		Run:  run,
	}
)

func init() {
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "配置文件路径")
	rootCmd.PersistentFlags().String("log-level", "info", "日志级别: debug, info, warn, error")
	rootCmd.PersistentFlags().String("log-file", "", "日志文件路径，默认输出到控制台")
	rootCmd.PersistentFlags().String("tcp-interval", "10m", "TCP 长连接探测间隔时间")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "程序执行失败: %v\n", err)
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) {
	// 初始化配置
	cfg, err := config.LoadConfig(cfgFile, args, cmd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "配置加载失败: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	log := logger.InitLogger(cfg.Global.LogLevel, cfg.Global.LogFile)
	
	// 打印启动信息
	log.Info().Msg("Net-Doctor 网络诊断工具启动")
	log.Info().Str("版本", "1.0.0").Msg("开始网络诊断监控")
	
	if len(cfg.Probes) == 0 {
		log.Warn().Msg("未配置任何探针，程序将退出")
		return
	}

	log.Info().Int("探针数量", len(cfg.Probes)).Msg("准备启动探针")

	// 创建上下文和信号处理
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 设置优雅关闭
	setupGracefulShutdown(cancel, log)

	// 启动探针调度器
	scheduler := scheduler.NewScheduler(log)
	if err := scheduler.Start(ctx, cfg); err != nil {
		log.Error().Err(err).Msg("探针调度器启动失败")
		os.Exit(1)
	}

	log.Info().Msg("Net-Doctor 正在运行中，按 Ctrl+C 停止...")
	
	// 等待所有探针完成
	scheduler.Wait()
	log.Info().Msg("Net-Doctor 已优雅关闭")
}

func setupGracefulShutdown(cancel context.CancelFunc, log *zerolog.Logger) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigCh
		log.Info().Str("信号", sig.String()).Msg("接收到停止信号")
		cancel()
	}()
}