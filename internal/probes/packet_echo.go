package probes

import (
	"context"
	"net"
	"time"

	"github.com/HelloAnner/net-doctor/internal/config"
	"github.com/rs/zerolog"
)

// PacketEchoProbe 网络质量探针
type PacketEchoProbe struct {
	BaseProbe
	Params config.PacketEchoParams
}

// Run 启动网络质量探针
func (p *PacketEchoProbe) Run(ctx context.Context, logger zerolog.Logger, target config.Target) error {
	logger = logger.With().
		Str("probe_name", p.Name).
		Str("probe_type", p.Type).
		Str("target", target.Address).
		Logger()

	logger.Info().
		Str("interval", p.Params.Interval.String()).
		Int("packet_size_kb", p.Params.PacketSizeKB).
		Str("timeout", p.Params.Timeout.String()).
		Msg("启动网络质量探针")

	ticker := time.NewTicker(p.Params.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info().Msg("网络质量探针接收到停止信号")
			return nil
		case <-ticker.C:
			p.executeEchoTest(logger, target)
		}
	}
}

// executeEchoTest 执行单次网络回声测试
func (p *PacketEchoProbe) executeEchoTest(logger zerolog.Logger, target config.Target) {
	startTime := time.Now()
	
	LogProbeStart(logger, StateDialing)
	
	// 建立TCP连接
	conn, err := net.DialTimeout("tcp", target.Address, p.Params.Timeout)
	if err != nil {
		latency := time.Since(startTime)
		LogProbeEnd(logger, StateDialing, ResultFailed, latency, err)
		
		logger.Error().
			Int64("latency_ms", latency.Milliseconds()).
			Err(err).
			Msg("网络连接失败")
		return
	}
	defer conn.Close()
	
	connectLatency := time.Since(startTime)
	LogProbeEnd(logger, StateDialing, ResultSuccess, connectLatency, nil)
	
	// 准备测试数据
	packetSize := p.Params.PacketSizeKB * 1024
	testData := make([]byte, packetSize)
	for i := range testData {
		testData[i] = byte(i % 256)
	}
	
	// 发送数据
	sendStart := time.Now()
	LogProbeStart(logger, StateSending)
	
	conn.SetWriteDeadline(time.Now().Add(p.Params.Timeout))
	bytesSent, err := conn.Write(testData)
	
	if err != nil {
		sendLatency := time.Since(sendStart)
		LogProbeEnd(logger, StateSending, ResultFailed, sendLatency, err)
		
		logger.Error().
			Int64("latency_ms", sendLatency.Milliseconds()).
			Err(err).
			Msg("数据发送失败")
		return
	}
	
	sendLatency := time.Since(sendStart)
	LogProbeEnd(logger, StateSending, ResultSuccess, sendLatency, nil)
	
	logger.Debug().
		Int("bytes_sent", bytesSent).
		Int64("send_latency_ms", sendLatency.Milliseconds()).
		Msg("数据发送成功")
	
	// 接收回声数据
	receiveStart := time.Now()
	LogProbeStart(logger, StateReceiving)
	
	receiveBuffer := make([]byte, packetSize)
	conn.SetReadDeadline(time.Now().Add(p.Params.Timeout))
	bytesReceived, err := conn.Read(receiveBuffer)
	
	var result ProbeResult
	var receiveLatency time.Duration
	
	if err != nil {
		result = ResultFailed
		receiveLatency = time.Since(receiveStart)
		LogProbeEnd(logger, StateReceiving, result, receiveLatency, err)
		
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			logger.Warn().
				Int64("latency_ms", receiveLatency.Milliseconds()).
				Msg("数据接收超时")
		} else {
			logger.Error().
				Int64("latency_ms", receiveLatency.Milliseconds()).
				Err(err).
				Msg("数据接收失败")
		}
		return
	}
	
	result = ResultSuccess
	receiveLatency = time.Since(receiveStart)
	
	LogProbeEnd(logger, StateReceiving, result, receiveLatency, nil)
	
	// 计算总往返时间
	totalRTT := time.Since(sendStart)
	
	// 验证接收到的数据
	dataValid := true
	if bytesReceived != bytesSent {
		dataValid = false
		logger.Warn().
			Int("sent_bytes", bytesSent).
			Int("received_bytes", bytesReceived).
			Msg("接收数据长度不匹配")
	} else {
		// 检查数据内容是否一致
		for i := 0; i < bytesReceived; i++ {
			if receiveBuffer[i] != testData[i] {
				dataValid = false
				logger.Warn().
					Int("position", i).
					Msg("接收数据内容不匹配")
				break
			}
		}
	}
	
	if !dataValid {
		result = ResultFailed
		logger.Error().Msg("数据完整性验证失败")
	}
	
	// 记录性能指标
	logger.Info().
		Int64("connect_latency_ms", connectLatency.Milliseconds()).
		Int64("send_latency_ms", sendLatency.Milliseconds()).
		Int64("receive_latency_ms", receiveLatency.Milliseconds()).
		Int64("total_rtt_ms", totalRTT.Milliseconds()).
		Int("packet_size_bytes", packetSize).
		Bool("data_valid", dataValid).
		Msg("网络质量测试完成")
	
	// 记录网络质量评估
	p.assessNetworkQuality(logger, totalRTT, connectLatency)
}

// assessNetworkQuality 评估网络质量
func (p *PacketEchoProbe) assessNetworkQuality(logger zerolog.Logger, rtt, connectLatency time.Duration) {
	// 简单的网络质量评估逻辑
	if rtt > 500*time.Millisecond {
		logger.Warn().
			Int64("rtt_ms", rtt.Milliseconds()).
			Msg("网络延迟较高")
	}
	
	if connectLatency > 200*time.Millisecond {
		logger.Warn().
			Int64("connect_latency_ms", connectLatency.Milliseconds()).
			Msg("连接建立延迟较高")
	}
	
	// 计算大致带宽（简化计算）
	if rtt > 0 {
		bandwidthKbps := float64(p.Params.PacketSizeKB*8*1024) / rtt.Seconds() / 1000
		logger.Debug().
			Float64("estimated_bandwidth_kbps", bandwidthKbps).
			Msg("估算网络带宽")
	}
}