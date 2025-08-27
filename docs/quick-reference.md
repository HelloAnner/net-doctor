# Net-Doctor 快速参考指南

## 🚀 快速启动

### 零配置启动
```bash
# 基础连通性测试
./net-doctor google.com:80

# 数据库连接测试
./net-doctor mysql-server:3306

# Redis连接测试
./net-doctor redis-server:6379
```

### 使用配置文件
```bash
# 使用默认示例配置
./net-doctor --config configs/example.yaml

# 自定义配置文件
./net-doctor --config /path/to/config.yaml

# 调试模式
./net-doctor --config config.yaml --log-level debug

# 输出到文件
./net-doctor --config config.yaml --log-file /var/log/net-doctor.log
```

## ⚙️ 配置参数速查

### 全局配置
```yaml
global:
  log_level: "info"          # debug, info, warn, error
  log_file: ""               # 留空则输出到控制台
```

### 目标定义
```yaml
targets:
  - name: "service-name"     # 目标名称（必填）
    address: "host:port"     # 地址（必填）
```

### 探针类型与参数

#### long_tcp (长连接探针)
```yaml
type: "long_tcp"
params:
  connections: 5             # 并发连接数 (默认: 5)
  connect_timeout: "5s"      # 连接超时 (默认: 5s)
  idle_duration: "10m"       # 空闲时长 (默认: 10m)
  probe_data: "SELECT 1"     # 探测数据 (可选)
  probe_timeout: "15s"       # 探测超时 (默认: 15s)
```

#### tcp_dial (TCP握手探针)
```yaml
type: "tcp_dial"
params:
  interval: "2s"             # 检查间隔 (默认: 2s)
  timeout: "1s"              # 连接超时 (默认: 1s)
```

#### dns_resolve (DNS解析探针)
```yaml
type: "dns_resolve"
target_host: "domain.com"    # 要解析的域名
params:
  interval: "30s"            # 检查间隔 (默认: 30s)
```

#### packet_echo (网络质量探针)
```yaml
type: "packet_echo"
params:
  interval: "5s"             # 检查间隔 (默认: 5s)
  packet_size_kb: 1          # 数据包大小KB (默认: 1)
  timeout: "3s"              # 超时时间 (默认: 3s)
```

## 📊 日志分析命令

### 基础查询
```bash
# 查看所有错误
jq 'select(.level == "error")' net-doctor.log

# 按探针名称过滤
jq 'select(.probe_name == "mysql_connectivity")' net-doctor.log

# 查看特定结果
jq 'select(.result == "TIMEOUT")' net-doctor.log
jq 'select(.result == "FAILED")' net-doctor.log
jq 'select(.result == "SUCCESS")' net-doctor.log
```

### 统计分析
```bash
# 统计各类结果数量
jq -r '.result' net-doctor.log | sort | uniq -c

# 按探针统计成功率
jq -r '.probe_name + ":" + .result' net-doctor.log | \
  awk -F: '{count[$1][$2]++} END {
    for(probe in count) {
      total = count[probe]["SUCCESS"] + count[probe]["FAILED"] + count[probe]["TIMEOUT"]
      if(total > 0) {
        rate = (count[probe]["SUCCESS"] / total) * 100
        printf "%-30s: %.2f%%\n", probe, rate
      }
    }
  }'

# 延迟统计
jq 'select(.latency_ms != null) | .latency_ms' net-doctor.log | \
  awk '{sum+=$1; count++; if(NR==1 || $1<min) min=$1; if(NR==1 || $1>max) max=$1} 
       END {print "平均:", sum/count "ms", "最小:", min "ms", "最大:", max "ms"}'
```

### 时间范围查询
```bash
# 查看最近1小时的日志
recent_time=$(($(date +%s) - 3600))000
jq "select(.time > $recent_time)" net-doctor.log

# 查看特定时间段
start_time="1693123400000"  # 时间戳(毫秒)
end_time="1693123500000"
jq "select(.time > $start_time and .time < $end_time)" net-doctor.log

# 按时间段统计失败次数
jq 'select(.result == "FAILED") | (.time/1000 | strftime("%Y-%m-%d %H"))' net-doctor.log | \
  sort | uniq -c
```

## 🔍 故障诊断流程

### 1. 快速检查
```bash
# 查看最近的错误
tail -n 100 net-doctor.log | jq 'select(.level == "error")'

# 检查探针状态
jq -r '.probe_name + ":" + .result' net-doctor.log | tail -n 20

# 实时监控
tail -f net-doctor.log | jq 'select(.result != "SUCCESS")'
```

### 2. 深度分析
```bash
# 分析错误模式
jq 'select(.result == "FAILED") | .error_msg' net-doctor.log | \
  sort | uniq -c | sort -nr

# 检查探针性能趋势
probe_name="mysql_connectivity"
jq "select(.probe_name == \"$probe_name\" and .latency_ms != null) | 
    {time: (.time/1000 | strftime(\"%H:%M\")), latency: .latency_ms}" net-doctor.log | \
  jq -s 'sort_by(.time)'

# 查找性能异常
jq 'select(.latency_ms != null and .latency_ms > 1000)' net-doctor.log
```

## 📋 常用配置模板

### 数据库监控模板
```yaml
global:
  log_level: "info"
  log_file: "/var/log/net-doctor-db.log"

targets:
  - name: "mysql-primary"
    address: "db-primary:3306"
  - name: "mysql-secondary"
    address: "db-secondary:3306"

probes:
  - name: "mysql_pool_simulation"
    type: "long_tcp"
    enabled: true
    target: "mysql-primary"
    params:
      connections: 10
      idle_duration: "15m"
      probe_data: "SELECT 1"
  
  - name: "mysql_basic_check"
    type: "tcp_dial"
    enabled: true
    target: "mysql-primary"
    params:
      interval: "2s"
      timeout: "1s"
```

### 微服务监控模板
```yaml
global:
  log_level: "info"
  log_file: "/var/log/net-doctor-services.log"

targets:
  - name: "api-gateway"
    address: "gateway.svc.cluster.local:8080"
  - name: "user-service"
    address: "user.svc.cluster.local:8080"
  - name: "order-service"
    address: "order.svc.cluster.local:8080"

probes:
  - name: "gateway_health"
    type: "tcp_dial"
    enabled: true
    target: "api-gateway"
    params:
      interval: "1s"
      timeout: "500ms"
  
  - name: "services_dns"
    type: "dns_resolve"
    enabled: true
    target_host: "user.svc.cluster.local"
    params:
      interval: "30s"
```

### DNS监控模板
```yaml
global:
  log_level: "info"
  log_file: "/var/log/net-doctor-dns.log"

probes:
  - name: "internal_dns"
    type: "dns_resolve"
    enabled: true
    target_host: "service.cluster.local"
    params:
      interval: "30s"
  
  - name: "external_dns"
    type: "dns_resolve"
    enabled: true
    target_host: "google.com"
    params:
      interval: "1m"
```

## 🛠️ 系统集成

### systemd 服务
```bash
# 创建服务文件
sudo tee /etc/systemd/system/net-doctor.service << EOF
[Unit]
Description=Net-Doctor Network Monitoring
After=network.target

[Service]
Type=simple
User=netdoctor
WorkingDirectory=/opt/net-doctor
ExecStart=/opt/net-doctor/net-doctor --config /opt/net-doctor/config.yaml
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

# 启动服务
sudo systemctl daemon-reload
sudo systemctl enable net-doctor
sudo systemctl start net-doctor
```

### 日志轮转
```bash
# 创建logrotate配置
sudo tee /etc/logrotate.d/net-doctor << EOF
/var/log/net-doctor*.log {
    daily
    rotate 30
    compress
    delaycompress
    missingok
    create 644 netdoctor netdoctor
    postrotate
        /bin/kill -HUP \$(cat /var/run/net-doctor.pid 2> /dev/null) 2> /dev/null || true
    endscript
}
EOF
```

### 告警脚本
```bash
#!/bin/bash
# net-doctor-alert.sh

LOG_FILE="/var/log/net-doctor.log"
WEBHOOK_URL="https://hooks.slack.com/services/YOUR/WEBHOOK/URL"
THRESHOLD=3

tail -f "$LOG_FILE" | while read line; do
    if echo "$line" | jq -e 'select(.result == "FAILED")' > /dev/null; then
        probe_name=$(echo "$line" | jq -r '.probe_name')
        
        # 检查最近5分钟失败次数
        recent_failures=$(tail -n 1000 "$LOG_FILE" | \
            jq -r "select(.probe_name == \"$probe_name\" and .result == \"FAILED\" and .time > $(date -d '5 minutes ago' +%s)000)" | \
            wc -l)
        
        if [ "$recent_failures" -ge "$THRESHOLD" ]; then
            curl -X POST "$WEBHOOK_URL" \
                -H 'Content-type: application/json' \
                --data "{\"text\":\"🚨 告警: $probe_name 失败${recent_failures}次\"}"
        fi
    fi
done
```

## ⚡ 性能调优建议

### 资源优化
- **CPU**: 每个探针约占用0.1% CPU，根据探针数量评估
- **内存**: 基础占用约10-20MB，每个长连接探针额外占用1-2MB
- **网络**: 根据监控频率和目标数量评估带宽需求

### 参数调优
```yaml
# 低负载配置（适合生产环境）
params:
  interval: "10s"      # 降低检查频率
  connections: 3       # 减少并发连接
  timeout: "3s"        # 适当增加超时

# 高精度配置（适合故障诊断）
params:
  interval: "1s"       # 提高检查频率
  connections: 10      # 增加并发测试
  timeout: "1s"        # 严格超时检测
```

## 📞 支持与帮助

### 常见问题
- **连接被拒绝**: 检查目标服务是否运行，端口是否正确
- **DNS解析失败**: 检查域名配置和DNS服务器设置
- **连接超时**: 检查网络连通性和防火墙配置
- **权限错误**: 确保运行用户有网络访问权限

### 调试技巧
```bash
# 开启详细日志
./net-doctor --config config.yaml --log-level debug

# 单独测试连通性
nc -zv hostname port
telnet hostname port

# 检查DNS解析
nslookup domain.com
dig domain.com
```