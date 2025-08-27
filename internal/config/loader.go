package config

import (
	"fmt"
	"net"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// LoadConfig 加载配置，支持命令行参数、配置文件和默认值
func LoadConfig(configFile string, args []string, cmd *cobra.Command) (*Config, error) {
	v := viper.New()
	
	// 设置默认值
	setDefaults(v)
	
	// 绑定命令行参数（必须在处理参数前绑定）
	bindCommandLineFlags(v, cmd)
	
	// 处理命令行参数
	if len(args) > 0 {
		// 如果提供了目标地址参数，创建默认配置
		target := Target{Name: "default", Address: args[0]}
		v.Set("targets", []Target{target})
		v.Set("probes", getDefaultProbes(v, args[0]))
	}
	
	// 加载配置文件
	if configFile != "" {
		v.SetConfigFile(configFile)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("读取配置文件失败: %v", err)
		}
	}
	
	// 解析配置到结构体
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("配置解析失败: %v", err)
	}
	
	// 验证配置
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	
	return &cfg, nil
}

// setDefaults 设置默认配置值
func setDefaults(v *viper.Viper) {
	// 全局配置默认值
	v.SetDefault("global.log_level", "info")
	v.SetDefault("global.log_file", "")
	
	// 探针参数默认值
	v.SetDefault("probes.params.connections", 3)
	v.SetDefault("probes.params.connect_timeout", "5s")
	v.SetDefault("probes.params.idle_duration", "10m")
	v.SetDefault("probes.params.probe_timeout", "15s")
	v.SetDefault("probes.params.interval", "2s")
	v.SetDefault("probes.params.timeout", "1s")
	v.SetDefault("probes.params.packet_size_kb", 1)
}

// getDefaultProbes 获取默认探针配置，包含所有四个探针
func getDefaultProbes(v *viper.Viper, targetAddress string) []ProbeConfig {
	// 从命令行参数获取 TCP 间隔
	tcpInterval := v.GetString("tcp-interval")
	if tcpInterval == "" {
		tcpInterval = "10m"
	}
	
	return []ProbeConfig{
		{
			Name:    "default_long_tcp",
			Type:    "long_tcp",
			Enabled: true,
			Target:  "default",
			Params: map[string]interface{}{
				"connections":     3,
				"connect_timeout": "5s",
				"idle_duration":   tcpInterval,
				"probe_timeout":   "15s",
			},
		},
		{
			Name:    "default_tcp_dial",
			Type:    "tcp_dial",
			Enabled: true,
			Target:  "default",
			Params: map[string]interface{}{
				"interval": "2s",
				"timeout":  "1s",
			},
		},
		{
			Name:       "default_dns_resolve",
			Type:       "dns_resolve",
			Enabled:    true,
			TargetHost: extractHost(targetAddress),
			Params: map[string]interface{}{
				"interval": "30s",
			},
		},
		{
			Name:    "default_packet_echo",
			Type:    "packet_echo",
			Enabled: true,
			Target:  "default",
			Params: map[string]interface{}{
				"interval":         "5s",
				"packet_size_kb":   1,
				"timeout":          "3s",
			},
		},
	}
}

// extractHost 从地址中提取主机名用于DNS解析
func extractHost(address string) string {
	if host, _, err := net.SplitHostPort(address); err == nil {
		return host
	}
	return address
}

// bindCommandLineFlags 绑定命令行参数到配置
func bindCommandLineFlags(v *viper.Viper, cmd *cobra.Command) {
	// 绑定命令行参数到viper
	v.BindPFlag("tcp-interval", cmd.PersistentFlags().Lookup("tcp-interval"))
	v.BindPFlag("global.log_level", cmd.PersistentFlags().Lookup("log-level"))
	v.BindPFlag("global.log_file", cmd.PersistentFlags().Lookup("log-file"))
}

// ParseDuration 解析时间字符串到Duration
func ParseDuration(dur interface{}) (time.Duration, error) {
	switch v := dur.(type) {
	case time.Duration:
		return v, nil
	case string:
		return time.ParseDuration(v)
	case int, int64:
		return time.Duration(v.(int64)) * time.Second, nil
	default:
		return 0, fmt.Errorf("不支持的时间格式: %v", dur)
	}
}

// GetLongTCPParams 从map中提取长连接探针参数
func GetLongTCPParams(params map[string]interface{}) (*LongTCPParams, error) {
	var p LongTCPParams
	
	if connections, ok := params["connections"]; ok {
		if conn, ok := connections.(int); ok {
			p.Connections = conn
		}
	}
	
	if timeout, ok := params["connect_timeout"]; ok {
		if dur, err := ParseDuration(timeout); err == nil {
			p.ConnectTimeout = dur
		}
	}
	
	if idle, ok := params["idle_duration"]; ok {
		if dur, err := ParseDuration(idle); err == nil {
			p.IdleDuration = dur
		}
	}
	
	if probeData, ok := params["probe_data"]; ok {
		if data, ok := probeData.(string); ok {
			p.ProbeData = data
		}
	}
	
	if probeTimeout, ok := params["probe_timeout"]; ok {
		if dur, err := ParseDuration(probeTimeout); err == nil {
			p.ProbeTimeout = dur
		}
	}
	
	return &p, nil
}

// GetTCPDialParams 从map中提取TCP握手探针参数
func GetTCPDialParams(params map[string]interface{}) (*TCPDialParams, error) {
	var p TCPDialParams
	
	if interval, ok := params["interval"]; ok {
		if dur, err := ParseDuration(interval); err == nil {
			p.Interval = dur
		}
	}
	
	if timeout, ok := params["timeout"]; ok {
		if dur, err := ParseDuration(timeout); err == nil {
			p.Timeout = dur
		}
	}
	
	return &p, nil
}

// GetDNSResolveParams 从map中提取DNS解析探针参数
func GetDNSResolveParams(params map[string]interface{}) (*DNSResolveParams, error) {
	var p DNSResolveParams
	
	if interval, ok := params["interval"]; ok {
		if dur, err := ParseDuration(interval); err == nil {
			p.Interval = dur
		}
	}
	
	return &p, nil
}

// GetPacketEchoParams 从map中提取网络质量探针参数
func GetPacketEchoParams(params map[string]interface{}) (*PacketEchoParams, error) {
	var p PacketEchoParams
	
	if interval, ok := params["interval"]; ok {
		if dur, err := ParseDuration(interval); err == nil {
			p.Interval = dur
		}
	}
	
	if size, ok := params["packet_size_kb"]; ok {
		if s, ok := size.(int); ok {
			p.PacketSizeKB = s
		}
	}
	
	if timeout, ok := params["timeout"]; ok {
		if dur, err := ParseDuration(timeout); err == nil {
			p.Timeout = dur
		}
	}
	
	return &p, nil
}