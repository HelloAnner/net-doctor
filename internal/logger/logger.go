package logger

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/rs/zerolog"
)

// InitLogger 初始化日志系统
func InitLogger(level, logFile string) *zerolog.Logger {
	// 设置日志级别
	logLevel := parseLogLevel(level)
	zerolog.SetGlobalLevel(logLevel)
	
	// 设置时间格式
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMs
	
	var output io.Writer
	
	if logFile != "" {
		// 输出到文件
		file, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			panic(fmt.Sprintf("无法打开日志文件: %v", err))
		}
		output = file
	} else {
		// 输出到控制台，使用彩色输出
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: "2006-01-02 15:04:05.000",
			FormatLevel: func(i interface{}) string {
				return strings.ToUpper(fmt.Sprintf("| %-6s|", i))
			},
			FormatMessage: func(i interface{}) string {
				return fmt.Sprintf("%s", i)
			},
		}
	}
	
	logger := zerolog.New(output).
		With().
		Timestamp().
		Logger()
	
	return &logger
}

// parseLogLevel 解析日志级别字符串
func parseLogLevel(level string) zerolog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return zerolog.DebugLevel
	case "info":
		return zerolog.InfoLevel
	case "warn", "warning":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	default:
		return zerolog.InfoLevel
	}
}