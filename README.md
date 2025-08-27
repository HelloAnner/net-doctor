# Net-Doctor 🩺

[![Go Version](https://img.shields.io/badge/Go-1.21%2B-blue)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)
[![中文文档](https://img.shields.io/badge/文档-中文-brightgreen)](README.md)

**Net-Doctor** 是一个面向应用的网络长期监控与诊断工具，专门用于检测和诊断难以复现的网络疑难杂症。

## ✨ 核心特性

- **🩺 场景化诊断**: 内置多种探针模式，直接对应常见的网络问题场景
- **🚀 开箱即用**: 零配置启动，直接运行即可开始监控
- **📊 结构化日志**: JSON格式日志输出，便于后续分析和集成
- **🔄 长期监控**: 专为长期运行设计，支持优雅关闭和信号处理
- **🔧 灵活配置**: 支持命令行参数、配置文件、默认值三级配置
- **🌐 多协议支持**: TCP连接、DNS解析、网络质量全面监控

## 🚀 快速开始

### 安装

```bash
# 方式1: 从源码构建
git clone <repository-url>
cd net-doctor
./scripts/build.sh

# 方式2: 直接下载二进制文件
# 从Release页面下载对应平台的二进制文件
```

### 开箱即用

```bash
# 最简单的使用方式，监控目标服务的连通性
./net-doctor google.com:80

# 监控数据库连接
./net-doctor mysql-server:3306

# 监控Redis服务
./net-doctor redis-server:6379
```

### 使用配置文件

```bash
# 使用示例配置文件
./net-doctor --config configs/example.yaml

# 指定自定义配置文件
./net-doctor --config /path/to/your/config.yaml
```

## 📋 配置说明

### 配置文件结构

```yaml
# 全局设置
global:
  log_level: "info"    # 日志级别: debug, info, warn, error
  log_file: ""         # 日志文件路径，留空则输出到控制台

# 目标列表
targets:
  - name: "mysql-db"
    address: "10.0.1.100:3306"
  
  - name: "redis-cache"
    address: "10.0.1.101:6379"

# 探针列表
probes:
  - name: "mysql_idle_check"
    type: "long_tcp"
    enabled: true
    target: "mysql-db"
    params:
      connections: 5
      idle_duration: "10m"
      probe_data: "SELECT 1"

  - name: "basic_connectivity"
    type: "tcp_dial"
    enabled: true
    target: "mysql-db"
    params:
      interval: "2s"
      timeout: "1s"
```

### 探针类型

| 探针类型 | 用途 | 关键参数 |
|---------|------|----------|
| `long_tcp` | 长连接空闲检测 | `idle_duration`, `connections` |
| `tcp_dial` | TCP连通性检查 | `interval`, `timeout` |
| `dns_resolve` | DNS解析监控 | `interval`, `target_host` |
| `packet_echo` | 网络质量测试 | `packet_size_kb`, `interval` |

## 🔍 诊断案例

### 场景: 数据库连接池空闲超时

**问题描述**: 应用在低峰期出现数据库连接超时错误

**诊断步骤**:

1. **部署Net-Doctor**:
   ```bash
   ./net-doctor --config mysql-monitor.yaml
   ```

2. **配置文件 (`mysql-monitor.yaml`)**:
   ```yaml
   global:
     log_level: "info"
     log_file: "/var/log/net-doctor-mysql.log"
   
   targets:
     - name: "prod-mysql"
       address: "10.0.1.100:3306"
   
   probes:
     - name: "idle_connection_test"
       type: "long_tcp"
       enabled: true
       target: "prod-mysql"
       params:
         connections: 5
         idle_duration: "15m"  # 模拟应用连接池空闲时间
         probe_data: "SELECT 1"
   
     - name: "basic_connectivity"
       type: "tcp_dial"
       enabled: true
       target: "prod-mysql"
       params:
         interval: "2s"
         timeout: "1s"
   ```

3. **分析日志**:
   ```bash
   # 查看基础连通性
   cat /var/log/net-doctor-mysql.log | grep 'basic_connectivity'
   
   # 查看长连接失败记录
   cat /var/log/net-doctor-mysql.log | grep 'idle_connection_test' | grep 'FAILED'
   ```

4. **诊断结果**:
   - 基础连通性始终正常 → 排除网络链路问题
   - 长连接在空闲15分钟后超时 → 确认是空闲连接被中断
   - 问题定位: 防火墙/NAT超时策略或MySQL wait_timeout设置

## 📊 日志分析

Net-Doctor输出结构化JSON日志，便于分析:

```json
{
  "time": 1693123456789,
  "level": "error",
  "probe_name": "idle_connection_test",
  "conn_id": 3,
  "state": "PROBING",
  "result": "TIMEOUT",
  "duration_ms": 15023,
  "error_msg": "read tcp 10.0.2.200:54321->10.0.1.100:3306: i/o timeout"
}
```

### 常用日志分析命令

```bash
# 查看所有错误
jq 'select(.level == "error")' net-doctor.log

# 按探针名称过滤
jq 'select(.probe_name == "mysql_idle_check")' net-doctor.log

# 查看超时事件
jq 'select(.result == "TIMEOUT")' net-doctor.log

# 统计成功率
jq -r '.result' net-doctor.log | sort | uniq -c
```

## 🛠️ 高级用法

### 命令行参数

```bash
# 设置日志级别
./net-doctor google.com:80 --log-level debug

# 输出到日志文件
./net-doctor google.com:80 --log-file /var/log/net-doctor.log

# 组合使用
./net-doctor google.com:80 --log-level debug --log-file /var/log/debug.log
```

### 生产环境部署

1. **使用systemd服务** (详见 `scripts/install.sh`)
2. **日志轮转**: 配置logrotate管理日志文件
3. **监控集成**: 将日志导入ELK、Loki等监控系统
4. **告警设置**: 基于日志结果设置告警规则

## 📁 项目结构

```
net-doctor/
├── cmd/net-doctor/     # 主程序入口
├── internal/           # 内部包
│   ├── config/        # 配置管理
│   ├── probes/        # 探针实现
│   ├── logger/        # 日志系统
│   └── scheduler/     # 调度器
├── configs/           # 配置文件示例
├── scripts/           # 构建和安装脚本
└── docs/              # 文档
```

## 🔧 开发指南

### 构建项目

```bash
# 安装依赖
go mod download

# 构建
go build -o net-doctor ./cmd/net-doctor

# 使用构建脚本
./scripts/build.sh
```

### 添加新探针

1. 在 `internal/probes/` 中实现新的探针类型
2. 在 `internal/probes/factory.go` 中注册新探针
3. 更新配置结构以支持新参数

## 🤝 贡献指南

欢迎提交Issue和Pull Request！

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件

## 🙏 致谢

感谢以下开源项目:
- [zerolog](https://github.com/rs/zerolog) - 高性能日志库
- [viper](https://github.com/spf13/viper) - 配置管理
- [cobra](https://github.com/spf13/cobra) - CLI框架

---

**Net-Doctor** - 让网络诊断变得简单而有效！ 🩺