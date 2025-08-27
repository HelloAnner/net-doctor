# Net-Doctor 实际应用场景示例

## 📖 目录

- [数据库连接池问题](#-数据库连接池问题)
- [微服务通信质量](#-微服务通信质量)  
- [DNS解析稳定性](#-dns解析稳定性)
- [网络设备监控](#-网络设备监控)
- [混合云网络诊断](#-混合云网络诊断)

## 🗄️ 数据库连接池问题

### 场景描述
应用在低峰期（如凌晨）出现数据库连接超时错误，但白天运行正常。

### 配置文件

```yaml
# database-timeout.yaml
global:
  log_level: "info"
  log_file: "/var/log/net-doctor-db.log"

targets:
  - name: "production-mysql"
    address: "mysql-prod.cluster.local:3306"

probes:
  # 模拟应用连接池行为
  - name: "connection_pool_simulation"
    type: "long_tcp"
    enabled: true
    target: "production-mysql"
    params:
      connections: 10           # 模拟连接池大小
      connect_timeout: "3s"
      idle_duration: "15m"      # 应用连接池空闲超时时间
      probe_data: "SELECT 1"    # MySQL健康检查
      probe_timeout: "10s"

  # 基础连通性监控
  - name: "basic_connectivity"
    type: "tcp_dial"
    enabled: true
    target: "production-mysql"
    params:
      interval: "5s"
      timeout: "1s"

  # 高频监控（检测瞬间中断）
  - name: "high_frequency_check"
    type: "tcp_dial"
    enabled: true
    target: "production-mysql"
    params:
      interval: "500ms"
      timeout: "200ms"
```

### 诊断步骤

1. **部署监控**:
   ```bash
   ./net-doctor --config database-timeout.yaml
   ```

2. **运行分析**: 让Net-Doctor运行至少24小时

3. **日志分析**:
   ```bash
   # 检查基础连通性
   jq 'select(.probe_name == "basic_connectivity") | .result' net-doctor-db.log | uniq -c
   
   # 查找长连接失败
   jq 'select(.probe_name == "connection_pool_simulation" and .result != "SUCCESS")' net-doctor-db.log
   
   # 分析失败时间模式
   jq 'select(.probe_name == "connection_pool_simulation" and .result == "TIMEOUT") | .time' net-doctor-db.log | \
     xargs -I {} date -d @{} +"%H:%M" | sort | uniq -c
   ```

4. **典型发现**:
   - 基础连通性始终正常
   - 长连接在空闲15分钟后开始超时
   - 超时集中在凌晨低峰期

5. **解决方案**:
   - 调整防火墙/NAT会话超时时间
   - 配置MySQL `wait_timeout` 参数
   - 应用层添加连接重试机制

## 🌐 微服务通信质量

### 场景描述
微服务之间调用偶尔超时，难以定位是网络问题还是服务问题。

### 配置文件

```yaml
# microservices-network.yaml
global:
  log_level: "info"
  log_file: "/var/log/net-doctor-microservices.log"

targets:
  - name: "user-service"
    address: "user-service.default.svc.cluster.local:8080"
  
  - name: "order-service" 
    address: "order-service.default.svc.cluster.local:8080"
  
  - name: "payment-service"
    address: "payment-service.default.svc.cluster.local:8080"

probes:
  # 服务连通性监控
  - name: "user_service_connectivity"
    type: "tcp_dial"
    enabled: true
    target: "user-service"
    params:
      interval: "1s"
      timeout: "500ms"

  - name: "order_service_connectivity"
    type: "tcp_dial"
    enabled: true
    target: "order-service"
    params:
      interval: "1s"
      timeout: "500ms"

  - name: "payment_service_connectivity"
    type: "tcp_dial"
    enabled: true
    target: "payment-service"
    params:
      interval: "1s"
      timeout: "500ms"

  # 网络质量测试（如果服务支持echo）
  - name: "network_quality_user_service"
    type: "packet_echo"
    enabled: false  # 需要服务端支持
    target: "user-service"
    params:
      interval: "5s"
      packet_size_kb: 2
      timeout: "2s"

  # DNS解析监控
  - name: "dns_internal_services"
    type: "dns_resolve"
    enabled: true
    target_host: "user-service.default.svc.cluster.local"
    params:
      interval: "30s"
```

### 关键指标分析

```bash
# 计算各服务的成功率
for service in user order payment; do
  total=$(jq 'select(.probe_name == "'${service}'_service_connectivity") | .result' net-doctor-microservices.log | wc -l)
  success=$(jq 'select(.probe_name == "'${service}'_service_connectivity" and .result == "SUCCESS")' net-doctor-microservices.log | wc -l)
  rate=$(echo "scale=2; $success * 100 / $total" | bc)
  echo "${service}-service: ${rate}%成功率"
done

# 分析延迟分布
jq 'select(.probe_name endswith "_connectivity" and .latency_ms != null) | {service: .probe_name, latency: .latency_ms}' net-doctor-microservices.log | \
  jq -s 'group_by(.service)[] | {service: .[0].service, avg_latency: (map(.latency) | add / length), max_latency: (map(.latency) | max)}'
```

## 🌍 DNS解析稳定性

### 场景描述
内部服务域名解析偶尔失败，影响服务发现。

### 配置文件

```yaml
# dns-stability.yaml
global:
  log_level: "info"
  log_file: "/var/log/net-doctor-dns.log"

probes:
  # 核心服务DNS解析
  - name: "dns_core_services"
    type: "dns_resolve"
    enabled: true
    target_host: "kubernetes.default.svc.cluster.local"
    params:
      interval: "30s"

  - name: "dns_database"
    type: "dns_resolve"
    enabled: true
    target_host: "mysql-primary.db.svc.cluster.local"
    params:
      interval: "30s"

  - name: "dns_cache"
    type: "dns_resolve"
    enabled: true
    target_host: "redis-cache.cache.svc.cluster.local"
    params:
      interval: "30s"

  # 外部DNS解析对比
  - name: "dns_external_benchmark"
    type: "dns_resolve"
    enabled: true
    target_host: "google.com"
    params:
      interval: "1m"

  # 递归DNS测试
  - name: "dns_recursive_test"
    type: "dns_resolve"
    enabled: true
    target_host: "github.com"
    params:
      interval: "1m"
```

### 监控分析

```bash
# DNS解析成功率统计
jq -r 'select(.type == "dns_resolve") | .probe_name + ":" + .result' net-doctor-dns.log | \
  awk -F: '{count[$1][$2]++} END {for(probe in count) {print probe ": Success=" count[probe]["SUCCESS"] ", Failed=" count[probe]["FAILED"]}}'

# 解析延迟分析
jq 'select(.type == "dns_resolve" and .result == "SUCCESS") | {probe: .probe_name, latency: .latency_ms, ips: (.resolved_ips | split(", ") | length)}' net-doctor-dns.log | \
  jq -s 'group_by(.probe)[] | {probe: .[0].probe, avg_latency: (map(.latency) | add / length), avg_ips: (map(.ips) | add / length)}'

# DNS变化检测
jq 'select(.type == "dns_resolve" and .result == "SUCCESS") | {time: .time, probe: .probe_name, ips: .resolved_ips}' net-doctor-dns.log | \
  jq -s 'group_by(.probe)[] | .[] | select(.ips != .[0].ips) | {time: .time, probe: .probe_name, new_ips: .ips, old_ips: .[0].ips}'
```

## 🌉 混合云网络诊断

### 场景描述
混合云环境中，本地数据中心与云服务之间的网络质量不稳定。

### 配置文件

```yaml
# hybrid-cloud.yaml
global:
  log_level: "info"
  log_file: "/var/log/net-doctor-hybrid.log"

targets:
  # 云服务端点
  - name: "aws_rds_mysql"
    address: "database-1.123456789012.us-east-1.rds.amazonaws.com:3306"
  
  - name: "azure_redis"
    address: "my-redis.redis.cache.windows.net:6380"
  
  - name: "gcp_cloud_sql"
    address: "my-project:us-central1:my-instance:3306"

  # 本地服务端点
  - name: "onprem_mysql"
    address: "mysql.onprem.local:3306"
  
  - name: "onprem_redis"
    address: "redis.onprem.local:6379"

probes:
  # 云服务监控
  - name: "cloud_rds_connectivity"
    type: "tcp_dial"
    enabled: true
    target: "aws_rds_mysql"
    params:
      interval: "2s"
      timeout: "3s"  # 云服务可能延迟较高

  - name: "cloud_redis_connectivity"
    type: "tcp_dial"
    enabled: true
    target: "azure_redis"
    params:
      interval: "2s"
      timeout: "3s"

  # 本地服务监控
  - name: "onprem_mysql_connectivity"
    type: "tcp_dial"
    enabled: true
    target: "onprem_mysql"
    params:
      interval: "1s"
      timeout: "1s"  # 本地网络延迟较低

  - name: "onprem_redis_connectivity"
    type: "tcp_dial"
    enabled: true
    target: "onprem_redis"
    params:
      interval: "1s"
      timeout: "1s"

  # 网络质量对比
  - name: "cross_cloud_latency"
    type: "tcp_dial"
    enabled: true
    target: "aws_rds_mysql"
    params:
      interval: "5s"
      timeout: "5s"
```

### 网络质量对比分析

```bash
# 对比云和本地服务的延迟
jq 'select(.probe_name endswith "_connectivity" and .result == "SUCCESS") | {service: .probe_name, latency: .latency_ms}' net-doctor-hybrid.log | \
  jq -s 'group_by(.service)[] | {service: .[0].service, avg_latency: (map(.latency) | add / length), samples: length}'

# 检测跨云网络抖动
jq 'select(.probe_name == "cross_cloud_latency" and .result == "SUCCESS") | .latency_ms' net-doctor-hybrid.log | \
  awk '{sum+=$1; sumsq+=$1*$1; if(NR==1){min=$1;max=$1} else {if($1<min)min=$1; if($1>max)max=$1}} END {print "Avg:", sum/NR, "Min:", min, "Max:", max, "StdDev:", sqrt(sumsq/NR - (sum/NR)**2)}'

# 找出网络异常时间段
jq 'select(.probe_name == "cross_cloud_latency" and .latency_ms > 1000) | .time' net-doctor-hybrid.log | \
  xargs -I {} date -d @{} +"%Y-%m-%d %H:%M" | sort | uniq -c
```

## 🖥️ 网络设备监控

### 场景描述
监控网络设备（路由器、交换机、防火墙）的管理接口可达性。

### 配置文件

```yaml
# network-devices.yaml
global:
  log_level: "info"
  log_file: "/var/log/net-doctor-devices.log"

targets:
  # 核心网络设备
  - name: "core_router_1"
    address: "192.168.1.1:22"
  
  - name: "core_router_2" 
    address: "192.168.1.2:22"
  
  - name: "firewall_primary"
    address: "192.168.1.10:443"
  
  - name: "firewall_secondary"
    address: "192.168.1.11:443"
  
  # 接入层交换机
  - name: "switch_floor_1"
    address: "192.168.10.1:23"
  
  - name: "switch_floor_2"
    address: "192.168.10.2:23"

probes:
  # SSH管理接口监控
  - name: "router_ssh_check"
    type: "tcp_dial"
    enabled: true
    target: "core_router_1"
    params:
      interval: "10s"
      timeout: "3s"

  - name: "router_backup_ssh_check"
    type: "tcp_dial"
    enabled: true
    target: "core_router_2"
    params:
      interval: "10s"
      timeout: "3s"

  # 防火墙Web管理界面
  - name: "firewall_web_check"
    type: "tcp_dial"
    enabled: true
    target: "firewall_primary"
    params:
      interval: "30s"
      timeout: "5s"

  - name: "firewall_backup_web_check"
    type: "tcp_dial"
    enabled: true
    target: "firewall_secondary"
    params:
      interval: "30s"
      timeout: "5s"

  # 交换机Telnet管理
  - name: "switch_telnet_floor1"
    type: "tcp_dial"
    enabled: true
    target: "switch_floor_1"
    params:
      interval: "1m"
      timeout: "2s"

  - name: "switch_telnet_floor2"
    type: "tcp_dial"
    enabled: true
    target: "switch_floor_2"
    params:
      interval: "1m"
      timeout: "2s"
```

### 设备健康状态分析

```bash
# 生成设备可用性报告
jq -r 'select(.probe_name | test("_check$")) | .probe_name + ":" + .result' net-doctor-devices.log | \
  awk -F: '{device_status[$1][$2]++} END {
    for(device in device_status) {
      total = device_status[device]["SUCCESS"] + device_status[device]["FAILED"] + device_status[device]["TIMEOUT"]
      availability = (device_status[device]["SUCCESS"] / total) * 100
      printf "%-30s: %.2f%% 可用性\n", device, availability
    }
  }'

# 检测设备故障时间段
jq 'select(.result != "SUCCESS") | {time: .time, device: .probe_name, issue: .result}' net-doctor-devices.log | \
  jq -s 'group_by(.device)[] | {device: .[0].device, failures: length, recent_failure: (map(.time) | max)}'
```

## 🔍 服务发现健康检查

### 场景描述
在微服务架构中，监控服务注册中心和服务发现机制的健康状态。

### 配置文件

```yaml
# service-discovery.yaml
global:
  log_level: "info"
  log_file: "/var/log/net-doctor-discovery.log"

targets:
  # 服务注册中心
  - name: "consul_primary"
    address: "consul-1.service.consul:8500"
  
  - name: "consul_secondary"
    address: "consul-2.service.consul:8500"
  
  - name: "etcd_cluster"
    address: "etcd.kube-system.svc.cluster.local:2379"

probes:
  # Consul健康检查
  - name: "consul_api_check"
    type: "tcp_dial"
    enabled: true
    target: "consul_primary"
    params:
      interval: "5s"
      timeout: "2s"

  - name: "consul_backup_check"
    type: "tcp_dial"
    enabled: true
    target: "consul_secondary"
    params:
      interval: "5s"
      timeout: "2s"

  # etcd健康检查
  - name: "etcd_client_check"
    type: "tcp_dial"
    enabled: true
    target: "etcd_cluster"
    params:
      interval: "3s"
      timeout: "1s"

  # 关键域名解析监控
  - name: "internal_service_dns"
    type: "dns_resolve"
    enabled: true
    target_host: "api-gateway.default.svc.cluster.local"
    params:
      interval: "15s"

  - name: "consul_service_dns"
    type: "dns_resolve"
    enabled: true
    target_host: "web-service.service.consul"
    params:
      interval: "15s"
```

### 服务发现质量分析

```bash
# 监控服务发现延迟
jq 'select(.type == "dns_resolve" and .result == "SUCCESS") | {service: .target_host, latency: .latency_ms}' net-doctor-discovery.log | \
  jq -s 'group_by(.service)[] | {service: .[0].service, avg_dns_latency: (map(.latency) | add / length)}'

# 检测服务注册中心故障切换
jq 'select(.probe_name | test("consul.*check")) | {time: .time, node: .probe_name, status: .result}' net-doctor-discovery.log | \
  jq -s 'group_by(.node)[] | {node: .[0].node, status_changes: (group_by(.status) | length)}'
```

## 📡 CDN和边缘节点监控

### 场景描述
监控CDN节点和边缘服务器的网络质量，确保用户访问体验。

### 配置文件

```yaml
# cdn-monitoring.yaml
global:
  log_level: "info"
  log_file: "/var/log/net-doctor-cdn.log"

targets:
  # CDN节点
  - name: "cdn_beijing"
    address: "beijing.cdn.example.com:80"
  
  - name: "cdn_shanghai"
    address: "shanghai.cdn.example.com:80"
  
  - name: "cdn_guangzhou"
    address: "guangzhou.cdn.example.com:80"
  
  # 边缘计算节点
  - name: "edge_north"
    address: "edge-north.example.com:443"
  
  - name: "edge_south"
    address: "edge-south.example.com:443"

probes:
  # CDN节点连通性
  - name: "cdn_beijing_connectivity"
    type: "tcp_dial"
    enabled: true
    target: "cdn_beijing"
    params:
      interval: "2s"
      timeout: "1s"

  - name: "cdn_shanghai_connectivity"
    type: "tcp_dial"
    enabled: true
    target: "cdn_shanghai"
    params:
      interval: "2s"
      timeout: "1s"

  - name: "cdn_guangzhou_connectivity"
    type: "tcp_dial"
    enabled: true
    target: "cdn_guangzhou"
    params:
      interval: "2s"
      timeout: "1s"

  # 边缘节点HTTPS检查
  - name: "edge_north_https"
    type: "tcp_dial"
    enabled: true
    target: "edge_north"
    params:
      interval: "5s"
      timeout: "3s"

  - name: "edge_south_https"
    type: "tcp_dial"
    enabled: true
    target: "edge_south"
    params:
      interval: "5s"
      timeout: "3s"

  # CDN DNS解析质量
  - name: "cdn_dns_resolution"
    type: "dns_resolve"
    enabled: true
    target_host: "cdn.example.com"
    params:
      interval: "1m"
```

### 地域网络质量对比

```bash
# 对比不同地域CDN节点的网络质量
for region in beijing shanghai guangzhou; do
  avg_latency=$(jq "select(.probe_name == \"cdn_${region}_connectivity\" and .result == \"SUCCESS\") | .latency_ms" net-doctor-cdn.log | \
    awk '{sum+=$1; count++} END {if(count>0) print sum/count; else print "N/A"}')
  echo "${region} CDN平均延迟: ${avg_latency}ms"
done

# 检测CDN故障切换模式
jq 'select(.probe_name | startswith("cdn_")) | {time: .time, region: (.probe_name | split("_")[1]), status: .result}' net-doctor-cdn.log | \
  jq -s 'group_by(.region)[] | {region: .[0].region, failure_rate: ((map(select(.status != "SUCCESS")) | length) / length * 100)}'
```

## 🎯 最佳实践总结

### 1. 监控架构设计
- **分层监控**: 同时部署基础连通性和高级探针
- **地域分布**: 在不同地理位置部署Net-Doctor实例
- **冗余备份**: 关键监控点配置多个探针

### 2. 配置管理策略
- **环境隔离**: 为不同环境(开发/测试/生产)使用独立配置
- **配置版本控制**: 将配置文件纳入Git管理
- **参数调优**: 根据网络质量逐步调整超时和间隔参数

### 3. 告警与集成
```bash
# 基于日志的实时告警脚本示例
#!/bin/bash
# alert-monitor.sh

tail -f /var/log/net-doctor.log | while read line; do
  # 检测连续失败
  if echo "$line" | jq -e 'select(.result == "FAILED")' > /dev/null; then
    probe_name=$(echo "$line" | jq -r '.probe_name')
    
    # 检查最近5分钟内该探针的失败次数
    recent_failures=$(tail -n 1000 /var/log/net-doctor.log | \
      jq -r "select(.probe_name == \"$probe_name\" and .result == \"FAILED\" and .time > $(date -d '5 minutes ago' +%s)000)" | \
      wc -l)
    
    if [ "$recent_failures" -ge 3 ]; then
      # 发送告警
      curl -X POST "https://hooks.slack.com/services/YOUR/SLACK/WEBHOOK" \
        -H 'Content-type: application/json' \
        --data "{\"text\":\"🚨 Net-Doctor告警: $probe_name 在5分钟内失败${recent_failures}次\"}"
    fi
  fi
done
```

### 4. 性能优化建议
- **资源控制**: 根据服务器性能调整并发连接数
- **日志轮转**: 配置logrotate避免日志文件过大
- **监控间隔**: 平衡监控精度和系统负载

### 5. 故障诊断工作流
1. **快速定位**: 使用基础连通性探针排除链路问题
2. **深度分析**: 使用长连接探针分析应用层问题
3. **根因分析**: 结合网络设备日志和应用日志
4. **验证修复**: 观察监控数据确认问题解决

### 6. 长期运行维护
- **定期检查**: 每周检查日志文件和磁盘空间
- **版本升级**: 关注新版本特性更新
- **配置备份**: 定期备份重要配置文件
- **性能监控**: 监控Net-Doctor自身的资源使用情况

### 7. 集成生态系统
- **日志收集**: 集成到ELK、Loki等日志系统
- **监控告警**: 与Prometheus、Alertmanager集成
- **自动化**: 通过CI/CD自动部署配置更新
- **可视化**: 使用Grafana等工具创建监控仪表板

通过这些实际场景的配置和监控，Net-Doctor能够帮助您深入理解网络行为，快速定位和解决复杂的网络问题。无论是传统的数据中心环境，还是现代的云原生架构，Net-Doctor都能提供精准的网络诊断能力。