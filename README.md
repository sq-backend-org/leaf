# leaf

分布式 ID 发号服务。核心思路：**K8s Lease 抢占 workerID + 雪花算法变体发号 + Redis 号段兜底**。

## 目录结构

| 路径 | 职责 |
| --- | --- |
| `cmd/main.go` | 程序入口，监听 SIGINT/SIGTERM 后优雅退出 |
| `server/` | 三个 HTTP 服务：业务 `:8080`、metrics `:9090`、pprof `127.0.0.1:6060` |
| `handler/` | gin 路由与发号接口，解析 `serviceType` 后调用 `core.LeafManager` |
| `core/` | 发号核心：workerID 抢占、租约续期、三种发号器、降级 |
| `metric/` | 自定义 Prometheus collector，直采 `runtime/metrics` |
| `redis/` | go-redis 客户端初始化（连接失败直接 panic） |

## ID 结构

64 位整型，符号位不用：

```text
[ 41 bit timestamp | 12 bit nodeID | 10 bit sequence ]
                      └─ 2 bit 预留 | 4 bit serviceType | 6 bit workerID
```

- 时间戳起点 `CustomEpoch = 2026-12-01 00:00:00 UTC`，41 位约可用 69 年
- `nodeID` 由 `packNodeID(serviceType, workerID)` 打包，`workerID` 只保留低 6 位
- 单节点单毫秒上限 1024 个 ID，序列耗尽时等待下一毫秒
- `core.UnpackID` 可回解 `timestamp/serviceType/workerID/seq`

## workerID 分配

workerID 被切成两段，对应两种运行形态：

- **0-39（分片区）**：服务副本数固定为 4，对应 4 个 K8s Lease（`leaf-lease-id-0..3`）。每个副本抢到 1 个 Lease 后占 10 个 workerID，即 `[0-9]`、`[10-19]`、`[20-29]`、`[30-39]`，每个 workerID 对应一个分片节点轮询发号，抬高单机吞吐。
- **40-63（预留区）**：留给运维临时扩容。抢不到 Lease 时用 Redis `SET leaf:reserved-worker-id:<id>` 随机顺序抢占，TTL 5 分钟，每 3 分钟校验归属并续期；此形态不分片，一个副本一个 workerID。

三处一致性依赖：

1. 主循环 `run` 每 10 秒检查 `latch.Held()`，丢失则先置 `disabled=true` 停止发号，再重新抢占后恢复
2. 预留区每 3 分钟比对 Redis 中的 podUID，被抢走或过期即停止发号
3. 重新抢占彻底失败时 `os.Exit(1)`，交给 K8s 重启

## 三种发号器

| 实现 | 场景 | 机制 |
| --- | --- | --- |
| `ShardedGenerator` | 抢到 Lease（主路径） | 每个 serviceType 建 10 个 `csid.Node`，`counter % 10` 轮询 |
| `Generator` | 抢到预留 workerID | 每个 serviceType 一个 `csid.Node` |
| `RedisGenerator` | 降级兜底 | `INCRBY leaf:reserved-id 1000` 批量取号段，热路径 CAS 本地自增 |

`LeafManager.Generate` 的链路：`disabled` 直接拒绝 → 按 `sharded` 选择分片/普通发号 → 任一步失败则降级到 `RedisGenerator`（不区分 serviceType）。

## 接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/v1/leaf/inner/:serviceType` | 不分片发号 |
| GET | `/api/v1/leaf/sharded/:serviceType` | 分片发号 |
| GET | `/api/v1/leaf/inner/redis` | 直接走 Redis 号段（自测用） |
| GET | `/health` | 健康检查 |
| GET | `:9090/metrics` | Prometheus 指标（goroutine、调度延迟、GC、堆内存） |
| GET | `127.0.0.1:6060/debug/pprof/` | 性能分析 |

`serviceType` 取值见 `core/const.go`：`0 Unknown / 1 Order / 2 Payment / 3 Stock / 4 User / 5 ECS / 6 EBS / 7 NET / 8 Other`，上限 15。

## 运行

```bash
go run ./cmd/main.go
```

- 默认走 `server.RunTest`：使用 `DefaultLeaseManager`（内存发号器），**无需 K8s 与 Redis**，便于本地联调
- `server.Run` 为生产模式：需要集群内 K8s Lease 权限与可用的 `127.0.0.1:6379` Redis

## 测试

```bash
go test ./core ./handler ./metric -cover
```

覆盖发号唯一性、位布局解包、号段降级、非法参数等纯逻辑；`core/lease_test.go` 中的 `Benchmark*` 需要真实 Redis，仅在 `-bench` 时执行。

