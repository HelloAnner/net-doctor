# Net-Doctor 故障诊断指南

## 📖 目录

- [日志分析技巧](#-日志分析技巧)
- [常见问题诊断](#-常见问题诊断)
- [性能调优](#-性能调优)
- [错误代码解读](#-错误代码解读)
- [最佳实践](#-最佳实践)

## 🔍 日志分析技巧

### 1. 基础日志过滤

```bash
# 查看所有错误日志
jq 'select(.level == "error")' net-doctor.log

# 按探针名称过滤
jq 'select(.probe_name == "mysql_connectivity")' net-doctor.log

# 查看特定时间段的日志
jq 'select(.time > 1693123400000 and .time < 1693123500000)' net-doctor.log

# 统计各类结果的数量
jq -r '.result' net-doctor.log | sort | uniq -c
```

### 2. 高级日志分析

```bash
# 分析延迟分布
jq 'select(.latency_ms != null) | .latency_ms' net-doctor.log | \
  sort -n | \
  awk '{sum+=$1; array[NR]=$1} END {for(i=1;i<=NR;i++){if(array[i]>=p95){print "P95: " array[i]; break}} print "Avg: " sum/NR}'}

# 找出最慢的连接
jq 'select(.latency_ms != null) | {probe: .probe_name, latency: .latency_ms}' net-doctor.log | \
  jq -s 'sort_by(.latency) | reverse | .[0:10]'

# 错误模式分析
jq 'select(.result == "FAILED") | .error_msg' net-doctor.log | \
  sort | uniq -c | sort -nr
```

### 3. 实时日志监控

```bash
# 实时查看日志
tail -f net-doctor.log | jq .

# 实时错误监控
tail -f net-doctor.log | jq 'select(.level == "error")'

# 实时性能监控
tail -f net-doctor.log | jq 'select(.latency_ms != null) | {time: .time, probe: .probe_name, latency: .latency_ms}'
```

## 🩺 常见问题诊断

### 1. TCP连接超时

**症状**: 
- 日志中大量 `result: "TIMEOUT"`
- 错误信息包含 `i/o timeout`

**可能原因**:
1. 网络链路问题
2. 防火墙阻挡
3. 目标服务未启动
4. 网络拥塞

**排查步骤**:
1. 使用 `ping` 检查基础网络连通性
2. 使用 `telnet` 或 `nc` 手动测试端口
3. 检查防火墙规则
4. 联系网络管理员排查链路问题

### 2. 连接被重置 (Connection Reset)

**症状**:
- `result: "RESET"`
- 错误信息包含 `connection reset by peer`

**可能原因**:
1. 服务端主动关闭连接
2. 中间设备（防火墙、负载均衡器）中断连接
3. 协议不匹配

**排查步骤**:
1. 检查服务端日志
2. 验证协议兼容性
3. 检查中间设备配置

### 3. DNS解析失败

**症状**:
- `result: "FAILED"` 
- 错误信息包含 `no such host` 或 `lookup failed`

**可能原因**:
1. DNS服务器配置问题
2. 域名不存在
3. 网络DNS解析限制

**排查步骤**:
1. 使用 `nslookup` 或 `dig` 测试DNS解析
2. 检查 `/etc/resolv.conf` 配置
3. 验证网络DNS设置

### 4. 长连接空闲超时

**症状**:
- 长连接探针在空闲期后失败
- 基础连通性探针正常

**可能原因**:
1. 防火墙/NAT会话超时
2. 服务端 `wait_timeout` 设置
3. 中间设备空闲连接清理

**排查步骤**:
1. 调整长连接探针的 `idle_duration` 进行测试
2. 检查服务端超时设置
3. 联系网络团队检查设备配置

## ⚡ 性能调优

### 1. 资源占用优化

```yaml
# 减少连接数（降低资源消耗）
params:
  connections: 3  # 默认5，可根据需要调整

# 调整检查频率
params:
  interval: "5s"  # 默认2s，降低频率减少负载
```

### 2. 网络参数优化

```yaml
# 合理设置超时时间
params:
  connect_timeout: "3s"  # 根据网络质量调整
  probe_timeout: "10s"   # 根据服务响应时间调整

# 调整数据包大小（网络质量探针）
params:
  packet_size_kb: 2      # 默认1KB，可适当增加
```

### 3. 日志优化

```yaml
# 生产环境使用适当的日志级别
global:
  log_level: "info"     # 生产环境建议info，调试时用debug
  
# 输出到文件避免控制台性能开销
global:
  log_file: "/var/log/net-doctor.log"
```

## 📋 错误代码解读

### 探针状态 (State)

| 状态 | 说明 |
|------|------|
| `DIALING` | 正在建立连接 |
| `IDLING` | 连接空闲中 |
| `PROBING` | 正在探测连接 |
| `CLOSING` | 正在关闭连接 |
| `RESOLVING` | DNS解析中 |
| `SENDING` | 发送数据中 |
| `RECEIVING` | 接收数据中 |

### 执行结果 (Result)

| 结果 | 说明 |
|------|------|
| `SUCCESS` | 操作成功 |
| `TIMEOUT` | 操作超时 |
| `RESET` | 连接被重置 |
| `FAILED` | 操作失败 |

### 常见错误信息

| 错误信息 | 含义 | 解决方案 |
|----------|------|----------|
| `i/o timeout` | I/O操作超时 | 检查网络质量，调整超时时间 |
| `connection refused` | 连接被拒绝 | 检查目标服务是否运行 |
| `no route to host` | 无法路由到主机 | 检查网络路由配置 |
| `connection reset by peer` | 对端重置连接 | 检查服务端配置 |
| `no such host` | 域名解析失败 | 检查DNS配置 |

## 🏆 最佳实践

### 1. 监控策略

- **分层监控**: 同时使用基础连通性和长连接探针
- **多目标监控**: 监控所有关键依赖服务
- **渐进调整**: 从保守参数开始，逐步调整优化

### 2. 告警设置

```bash
# 基于日志设置告警规则

# 连续5次连接失败
jq 'select(.result == "FAILED") | .probe_name' net-doctor.log | \
  uniq -c | awk '$1 >= 5 {print "ALERT: " $2 " has " $1 " consecutive failures"}'

# 延迟超过阈值
jq 'select(.latency_ms > 1000) | {probe: .probe_name, latency: .latency_ms}' net-doctor.log
```

### 3. 维护建议

- **定期检查**: 每周检查日志文件和磁盘空间
- **版本升级**: 关注新版本特性更新
- **配置备份**: 定期备份重要配置文件
- **性能监控**: 监控Net-Doctor自身的资源使用情况

### 4. 集成建议

- **日志收集**: 集成到ELK、Loki等日志系统
- **监控告警**: 与Prometheus、Alertmanager集成
- **自动化**: 通过CI/CD自动部署配置更新

## 🆘 获取帮助

如果遇到无法解决的问题：

1. 检查日志文件获取详细错误信息
2. 使用 `--log-level debug` 开启调试日志
3. 查阅本项目文档和示例
4. 提交Issue并提供详细的重现步骤

---

**记住**: Net-Doctor是一个诊断工具，它帮助您发现问题，但解决问题的关键在于对网络和系统架构的深入理解。