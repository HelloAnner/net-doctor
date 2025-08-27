package config

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Global: GlobalConfig{
			LogLevel: "info",
			LogFile:  "",
		},
		Targets: []Target{
			{
				Name:    "example-mysql",
				Address: "localhost:3306",
			},
			{
				Name:    "example-redis",
				Address: "localhost:6379",
			},
		},
		Probes: []ProbeConfig{
			{
				Name:    "mysql_idle_connection",
				Type:    "long_tcp",
				Enabled: true,
				Target:  "example-mysql",
				Params: map[string]interface{}{
					"connections":     5,
					"connect_timeout": "5s",
					"idle_duration":   "10m",
					"probe_data":      "SELECT 1",
					"probe_timeout":   "15s",
				},
			},
			{
				Name:    "mysql_connectivity",
				Type:    "tcp_dial",
				Enabled: true,
				Target:  "example-mysql",
				Params: map[string]interface{}{
					"interval": "2s",
					"timeout":  "1s",
				},
			},
			{
				Name:    "redis_connectivity",
				Type:    "tcp_dial",
				Enabled: true,
				Target:  "example-redis",
				Params: map[string]interface{}{
					"interval": "2s",
					"timeout":  "1s",
				},
			},
			{
				Name:       "dns_check",
				Type:       "dns_resolve",
				Enabled:    true,
				TargetHost: "google.com",
				Params: map[string]interface{}{
					"interval": "30s",
				},
			},
		},
	}
}

// MinimalConfig 返回最小配置（用于命令行参数）
func MinimalConfig(target string) *Config {
	return &Config{
		Global: GlobalConfig{
			LogLevel: "info",
			LogFile:  "",
		},
		Targets: []Target{
			{
				Name:    "default",
				Address: target,
			},
		},
		Probes: []ProbeConfig{
			{
				Name:    "long_tcp_default",
				Type:    "long_tcp",
				Enabled: true,
				Target:  "default",
				Params: map[string]interface{}{
					"connections":     3,
					"connect_timeout": "5s",
					"idle_duration":   "10m",
					"probe_timeout":   "15s",
				},
			},
			{
				Name:    "tcp_dial_default",
				Type:    "tcp_dial",
				Enabled: true,
				Target:  "default",
				Params: map[string]interface{}{
					"interval": "2s",
					"timeout":  "1s",
				},
			},
		},
	}
}