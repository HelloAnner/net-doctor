package probes

import (
	"context"
	"net"
	"strings"
	"time"

	"github.com/HelloAnner/net-doctor/internal/config"
	"github.com/rs/zerolog"
)

// DNSResolveProbe DNS解析探针
type DNSResolveProbe struct {
	BaseProbe
	TargetHost string
	Params     config.DNSResolveParams
}

// Run 启动DNS解析探针
func (p *DNSResolveProbe) Run(ctx context.Context, logger zerolog.Logger, target config.Target) error {
	logger = logger.With().
		Str("probe_name", p.Name).
		Str("probe_type", p.Type).
		Str("domain", p.TargetHost).
		Logger()

	logger.Info().
		Str("interval", p.Params.Interval.String()).
		Msg("启动DNS解析探针")

	ticker := time.NewTicker(p.Params.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info().Msg("DNS解析探针接收到停止信号")
			return nil
		case <-ticker.C:
			p.executeDNSResolution(logger)
		}
	}
}

// executeDNSResolution 执行单次DNS解析
func (p *DNSResolveProbe) executeDNSResolution(logger zerolog.Logger) {
	startTime := time.Now()
	
	LogProbeStart(logger, StateResolving)
	
	// 执行DNS解析
	ips, err := net.LookupIP(p.TargetHost)
	
	var result ProbeResult
	var latency time.Duration
	
	if err != nil {
		result = ResultFailed
		latency = time.Since(startTime)
		LogProbeEnd(logger, StateResolving, result, latency, err)
		
		logger.Error().
			Int64("latency_ms", latency.Milliseconds()).
			Err(err).
			Msg("DNS解析失败")
		return
	}
	
	latency = time.Since(startTime)
	result = ResultSuccess
	
	// 提取IP地址字符串
	ipStrings := make([]string, len(ips))
	for i, ip := range ips {
		ipStrings[i] = ip.String()
	}
	
	resolvedIPs := strings.Join(ipStrings, ", ")
	
	LogProbeEnd(logger, StateResolving, result, latency, nil)
	
	// 记录成功的解析结果
	logger.Info().
		Int64("latency_ms", latency.Milliseconds()).
		Str("resolved_ips", resolvedIPs).
		Int("ip_count", len(ips)).
		Msg("DNS解析成功")
	
	// 记录解析详情
	if len(ips) == 0 {
		logger.Warn().Msg("DNS解析返回空结果")
	}
	
	// 检查是否有IPv4和IPv6地址
	hasIPv4 := false
	hasIPv6 := false
	for _, ip := range ips {
		if ip.To4() != nil {
			hasIPv4 = true
		} else {
			hasIPv6 = true
		}
	}
	
	if hasIPv4 {
		logger.Debug().Msg("解析到IPv4地址")
	}
	if hasIPv6 {
		logger.Debug().Msg("解析到IPv6地址")
	}
	
	// 记录性能指标
	if latency > 100*time.Millisecond {
		logger.Warn().
			Int64("latency_ms", latency.Milliseconds()).
			Msg("DNS解析延迟较高")
	}
	
	// 如果解析到的IP地址发生变化，记录警告
	p.checkIPChanges(logger, resolvedIPs)
}

// lastResolvedIPs 记录上次解析的IP地址
var lastResolvedIPs = make(map[string]string)

// checkIPChanges 检查IP地址是否发生变化
func (p *DNSResolveProbe) checkIPChanges(logger zerolog.Logger, currentIPs string) {
	lastIPs, exists := lastResolvedIPs[p.TargetHost]
	
	if exists && lastIPs != currentIPs {
		logger.Warn().
			Str("previous_ips", lastIPs).
			Str("current_ips", currentIPs).
			Msg("DNS解析结果发生变化")
	}
	
	lastResolvedIPs[p.TargetHost] = currentIPs
}