package probes

import (
	"fmt"

	"github.com/HelloAnner/net-doctor/internal/config"
)

// NewProber 工厂函数，根据配置创建具体的探针实例
func NewProber(probeConfig config.ProbeConfig) (Prober, error) {
	if !probeConfig.Enabled {
		return nil, fmt.Errorf("探针 %s 已禁用", probeConfig.Name)
	}

	switch probeConfig.Type {
	case "long_tcp":
		return NewLongTCPProbe(probeConfig)
	case "tcp_dial":
		return NewTCPDialProbe(probeConfig)
	case "dns_resolve":
		return NewDNSResolveProbe(probeConfig)
	case "packet_echo":
		return NewPacketEchoProbe(probeConfig)
	default:
		return nil, fmt.Errorf("不支持的探针类型: %s", probeConfig.Type)
	}
}

// NewLongTCPProbe 创建长连接探针
func NewLongTCPProbe(probeConfig config.ProbeConfig) (*LongTCPProbe, error) {
	params, err := config.GetLongTCPParams(probeConfig.Params)
	if err != nil {
		return nil, fmt.Errorf("长连接探针参数解析失败: %v", err)
	}

	// 验证必要参数
	if params.Connections <= 0 {
		return nil, fmt.Errorf("连接数必须大于0")
	}
	if params.IdleDuration <= 0 {
		return nil, fmt.Errorf("空闲时间必须大于0")
	}

	return &LongTCPProbe{
		BaseProbe: BaseProbe{
			Name: probeConfig.Name,
			Type: probeConfig.Type,
		},
		Params: *params,
	}, nil
}

// NewTCPDialProbe 创建TCP握手探针
func NewTCPDialProbe(probeConfig config.ProbeConfig) (*TCPDialProbe, error) {
	params, err := config.GetTCPDialParams(probeConfig.Params)
	if err != nil {
		return nil, fmt.Errorf("TCP握手探针参数解析失败: %v", err)
	}

	// 验证必要参数
	if params.Interval <= 0 {
		return nil, fmt.Errorf("检查间隔必须大于0")
	}

	return &TCPDialProbe{
		BaseProbe: BaseProbe{
			Name: probeConfig.Name,
			Type: probeConfig.Type,
		},
		Params: *params,
	}, nil
}

// NewDNSResolveProbe 创建DNS解析探针
func NewDNSResolveProbe(probeConfig config.ProbeConfig) (*DNSResolveProbe, error) {
	if probeConfig.TargetHost == "" {
		return nil, fmt.Errorf("DNS探针必须指定目标域名")
	}

	params, err := config.GetDNSResolveParams(probeConfig.Params)
	if err != nil {
		return nil, fmt.Errorf("DNS解析探针参数解析失败: %v", err)
	}

	// 验证必要参数
	if params.Interval <= 0 {
		return nil, fmt.Errorf("检查间隔必须大于0")
	}

	return &DNSResolveProbe{
		BaseProbe: BaseProbe{
			Name: probeConfig.Name,
			Type: probeConfig.Type,
		},
		TargetHost: probeConfig.TargetHost,
		Params:     *params,
	}, nil
}

// NewPacketEchoProbe 创建网络质量探针
func NewPacketEchoProbe(probeConfig config.ProbeConfig) (*PacketEchoProbe, error) {
	params, err := config.GetPacketEchoParams(probeConfig.Params)
	if err != nil {
		return nil, fmt.Errorf("网络质量探针参数解析失败: %v", err)
	}

	// 验证必要参数
	if params.Interval <= 0 {
		return nil, fmt.Errorf("检查间隔必须大于0")
	}
	if params.PacketSizeKB <= 0 {
		return nil, fmt.Errorf("数据包大小必须大于0")
	}

	return &PacketEchoProbe{
		BaseProbe: BaseProbe{
			Name: probeConfig.Name,
			Type: probeConfig.Type,
		},
		Params: *params,
	}, nil
}