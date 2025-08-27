package probes

import (
	"context"
	"net"
	"time"

	"github.com/HelloAnner/net-doctor/internal/config"
	"github.com/rs/zerolog"
)

// TCPDialProbe TCP握手探针
type TCPDialProbe struct {
	BaseProbe
	Params config.TCPDialParams
}

// Run 启动TCP握手探针
func (p *TCPDialProbe) Run(ctx context.Context, logger zerolog.Logger, target config.Target) error {
	logger = logger.With().
		Str("probe_name", p.Name).
		Str("probe_type", p.Type).
		Str("target", target.Address).
		Logger()

	logger.Info().
		Str("interval", p.Params.Interval.String()).
		Str("timeout", p.Params.Timeout.String()).
		Msg("启动TCP握手探针")

	ticker := time.NewTicker(p.Params.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info().Msg("TCP握手探针接收到停止信号")
			return nil
		case <-ticker.C:
			p.executeDialTest(logger, target)
		}
	}
}

// executeDialTest 执行单次TCP握手测试
func (p *TCPDialProbe) executeDialTest(logger zerolog.Logger, target config.Target) {
	startTime := time.Now()
	
	LogProbeStart(logger, StateDialing)
	
	// 执行TCP连接
	conn, err := net.DialTimeout("tcp", target.Address, p.Params.Timeout)
	
	var result ProbeResult
	var latency time.Duration
	
	if err != nil {
		result = ResultFailed
		latency = time.Since(startTime)
		LogProbeEnd(logger, StateDialing, result, latency, err)
		
		// 记录详细的错误信息
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			logger.Warn().
				Int64("latency_ms", latency.Milliseconds()).
				Msg("TCP连接超时")
		} else {
			logger.Error().
				Int64("latency_ms", latency.Milliseconds()).
				Err(err).
				Msg("TCP连接失败")
		}
		return
	}
	
	// 连接成功，立即关闭
	defer conn.Close()
	
	latency = time.Since(startTime)
	result = ResultSuccess
	
	LogProbeEnd(logger, StateDialing, result, latency, nil)
	
	// 记录成功的连接延迟
	logger.Info().
		Int64("latency_ms", latency.Milliseconds()).
		Msg("TCP连接成功")
	
	// 记录性能指标
	if latency > p.Params.Timeout/2 {
		logger.Warn().
			Int64("latency_ms", latency.Milliseconds()).
			Int64("timeout_ms", p.Params.Timeout.Milliseconds()).
			Msg("TCP连接延迟较高")
	}
}