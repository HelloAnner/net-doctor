package probes

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/HelloAnner/net-doctor/internal/config"
	"github.com/rs/zerolog"
)

// LongTCPProbe 长连接空闲探针
type LongTCPProbe struct {
	BaseProbe
	Params config.LongTCPParams
}

// Run 启动长连接探针
func (p *LongTCPProbe) Run(ctx context.Context, logger zerolog.Logger, target config.Target) error {
	logger = logger.With().
		Str("probe_name", p.Name).
		Str("probe_type", p.Type).
		Str("target", target.Address).
		Logger()

	logger.Info().
		Int("connections", p.Params.Connections).
		Str("idle_duration", p.Params.IdleDuration.String()).
		Msg("启动长连接探针")

	var wg sync.WaitGroup
	
	// 为每个连接启动一个goroutine
	for i := 0; i < p.Params.Connections; i++ {
		connID := i + 1
		wg.Add(1)
		
		go func(id int) {
			defer wg.Done()
			connLogger := logger.With().Int("conn_id", id).Logger()
			p.connectionWorker(ctx, connLogger, target, id)
		}(connID)
	}

	wg.Wait()
	logger.Info().Msg("长连接探针所有工作线程已结束")
	return nil
}

// connectionWorker 单个连接的工作循环
func (p *LongTCPProbe) connectionWorker(ctx context.Context, logger zerolog.Logger, target config.Target, connID int) {
	for {
		select {
		case <-ctx.Done():
			logger.Info().Msg("连接工作线程接收到停止信号")
			return
		default:
			// 执行一次完整的探测周期
			p.executeProbeCycle(ctx, logger, target, connID)
		}
	}
}

// executeProbeCycle 执行单个探测周期：连接->空闲->探测->关闭
func (p *LongTCPProbe) executeProbeCycle(ctx context.Context, logger zerolog.Logger, target config.Target, connID int) {
	startTime := time.Now()
	
	// 1. 建立连接
	LogProbeStart(logger, StateDialing)
	conn, err := net.DialTimeout("tcp", target.Address, p.Params.ConnectTimeout)
	if err != nil {
		LogProbeEnd(logger, StateDialing, ResultFailed, time.Since(startTime), err)
		return
	}
	defer conn.Close()
	
	LogProbeEnd(logger, StateDialing, ResultSuccess, time.Since(startTime), nil)

	// 2. 空闲等待
	idleStart := time.Now()
	LogProbeStart(logger, StateIdling)
	
	select {
	case <-ctx.Done():
		logger.Info().Msg("空闲期间接收到停止信号")
		return
	case <-time.After(p.Params.IdleDuration):
		// 空闲结束
	}
	
	LogProbeEnd(logger, StateIdling, ResultSuccess, time.Since(idleStart), nil)

	// 3. 探测连接
	probeStart := time.Now()
	LogProbeStart(logger, StateProbing)
	
	var result ProbeResult
	var probeErr error
	
	if p.Params.ProbeData != "" {
		// 设置写超时
		conn.SetWriteDeadline(time.Now().Add(p.Params.ProbeTimeout))
		
		// 发送探测数据
		_, err := conn.Write([]byte(p.Params.ProbeData))
		if err != nil {
			result = ResultFailed
			probeErr = fmt.Errorf("发送探测数据失败: %v", err)
		} else {
			// 设置读超时并等待响应（如果有的话）
			conn.SetReadDeadline(time.Now().Add(p.Params.ProbeTimeout))
			
			// 读取响应（简单读取一个字节来检查连接是否活跃）
			buf := make([]byte, 1)
			_, err := conn.Read(buf)
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					result = ResultTimeout
					probeErr = fmt.Errorf("读取响应超时")
				} else {
					result = ResultFailed
					probeErr = fmt.Errorf("读取响应失败: %v", err)
				}
			} else {
				result = ResultSuccess
			}
		}
	} else {
		// 如果没有指定探测数据，只是检查连接是否仍然有效
		// 尝试设置一个短暂的超时来检查连接状态
		conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		
		buf := make([]byte, 1)
		_, err := conn.Read(buf)
		if err != nil {
			// 预期会超时或出错，因为对方可能不会发送数据
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				result = ResultSuccess // 超时表示连接仍然存在
			} else {
				result = ResultFailed
				probeErr = fmt.Errorf("连接检查失败: %v", err)
			}
		} else {
			result = ResultSuccess
		}
	}
	
	LogProbeEnd(logger, StateProbing, result, time.Since(probeStart), probeErr)

	// 4. 关闭连接
	closeStart := time.Now()
	LogProbeStart(logger, StateClosing)
	
	if err := conn.Close(); err != nil {
		LogProbeEnd(logger, StateClosing, ResultFailed, time.Since(closeStart), err)
	} else {
		LogProbeEnd(logger, StateClosing, ResultSuccess, time.Since(closeStart), nil)
	}

	// 记录整个周期的耗时
	totalDuration := time.Since(startTime)
	logger.Info().
		Int64("total_duration_ms", totalDuration.Milliseconds()).
		Msg("完整探测周期完成")
}