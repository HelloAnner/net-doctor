package config

import (
	"fmt"
	"net"
	"time"
)

// GlobalConfig 全局配置
type GlobalConfig struct {
	LogLevel string `mapstructure:"log_level"`
	LogFile  string `mapstructure:"log_file"`
}

// Target 目标地址配置
type Target struct {
	Name    string `mapstructure:"name"`
	Address string `mapstructure:"address"`
}

// ProbeConfig 探针配置
type ProbeConfig struct {
	Name      string                 `mapstructure:"name"`
	Type      string                 `mapstructure:"type"`
	Enabled   bool                   `mapstructure:"enabled"`
	Target    string                 `mapstructure:"target"`
	TargetHost string                `mapstructure:"target_host"`
	Params    map[string]interface{} `mapstructure:"params"`
}

// Config 完整配置
type Config struct {
	Global  GlobalConfig  `mapstructure:"global"`
	Targets []Target      `mapstructure:"targets"`
	Probes  []ProbeConfig `mapstructure:"probes"`
}

// LongTCPParams 长连接探针参数
type LongTCPParams struct {
	Connections     int           `mapstructure:"connections"`
	ConnectTimeout  time.Duration `mapstructure:"connect_timeout"`
	IdleDuration    time.Duration `mapstructure:"idle_duration"`
	ProbeData       string        `mapstructure:"probe_data"`
	ProbeTimeout    time.Duration `mapstructure:"probe_timeout"`
}

// TCPDialParams TCP握手探针参数
type TCPDialParams struct {
	Interval time.Duration `mapstructure:"interval"`
	Timeout  time.Duration `mapstructure:"timeout"`
}

// DNSResolveParams DNS解析探针参数
type DNSResolveParams struct {
	Interval time.Duration `mapstructure:"interval"`
}

// PacketEchoParams 网络质量探针参数
type PacketEchoParams struct {
	Interval      time.Duration `mapstructure:"interval"`
	PacketSizeKB  int           `mapstructure:"packet_size_kb"`
	Timeout       time.Duration `mapstructure:"timeout"`
}

// Validate 验证配置有效性
func (c *Config) Validate() error {
	// 验证目标地址格式
	for _, target := range c.Targets {
		if _, _, err := net.SplitHostPort(target.Address); err != nil {
			return fmt.Errorf("目标地址格式错误 %s: %v", target.Address, err)
		}
	}

	// 验证探针配置
	for _, probe := range c.Probes {
		if !probe.Enabled {
			continue
		}

		// 检查探针类型是否支持
		switch probe.Type {
		case "long_tcp", "tcp_dial", "dns_resolve", "packet_echo":
			// 类型有效
		default:
			return fmt.Errorf("不支持的探针类型: %s", probe.Type)
		}

		// 检查目标引用
		if probe.Type != "dns_resolve" && probe.Target == "" {
			return fmt.Errorf("探针 %s 必须指定目标", probe.Name)
		}

		if probe.Type == "dns_resolve" && probe.TargetHost == "" {
			return fmt.Errorf("DNS探针 %s 必须指定目标域名", probe.Name)
		}
	}

	return nil
}

// FindTarget 根据名称查找目标
func (c *Config) FindTarget(name string) (*Target, error) {
	for _, target := range c.Targets {
		if target.Name == name {
			return &target, nil
		}
	}
	return nil, fmt.Errorf("未找到目标: %s", name)
}