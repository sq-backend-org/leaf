package core

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/tochemey/kubelatch"
)

type LeafManager struct {
	namespace string
	podUID    string

	mu        sync.Mutex
	latch     *kubelatch.Latch // 当前持有的 latch
	leaseName string           // 当前持有的 Lease 名称

	workerID int64
	disabled atomic.Bool // true = 停止发号

	generator       *Generator
	sharedGenerator *ShardedGenerator
	redisGenerator  *RedisGenerator
	rdb             *redis.Client
}

func NewLeafManager(ctx context.Context, rdb *redis.Client) *LeafManager {
	m := &LeafManager{
		namespace: namespaceLeafOperator,
		workerID:  -1,
		rdb:       rdb,
		podUID:    getEnv("POD_UID"),
	}
	err := m.leasePreCheck()
	if err != nil {
		panic(err)
	}

	err = m.buildGenerator(ctx)
	if err != nil {
		panic(err)
	}

	go m.run(ctx)

	return m
}

// DefaultLeaseManager shared generator is default behavior
func DefaultLeaseManager(ctx context.Context) *LeafManager {
	m := &LeafManager{
		namespace: namespaceLeafOperator,
		podUID:    getEnv("POD_UID"),
	}

	m.sharedGenerator, _ = NewSharedGenerator(ctx, 2)
	m.generator, _ = NewGenerator(ctx, 41)
	return m
}

// Generate 发号入口
//
// 1、ID：timestamp：41位，nodeID：2(预留reservedId[1,2]) + 4(业务类型serviceType) + 6(workerId)，sequence：低10位为序列号
//
//		[ timestamp |               nodeID                  |  sequence ]
//	 [ timestamp | reservedID |  serviceType |  workID   |  sequence ]
//		| 41 bytes  |   2 bytes  |    4 bytes   |  6 bytes  |  10 byte  |
//
// 2、workID 分配原则，拆分为两部分 【0-39】（分片），【40-63】（不分片)。
//
// 【0-39】： 服务副本数固定为4不可变，即lease池大小（leaf-lease-id-0、leaf-lease-id-1、leaf-lease-id-2、leaf-lease-id-3），服务共同抢占4个lease并维护续租，每个服务10个分片，每个分片占一个workID。即：4个服务分片情况【0-9】【10-19】【20-29】【30-39】
//
// 【40-63】：留给运维人员，临时增加的副本，无法抢占到lease，则通过redis抢占这个区间workID，服务不做分片，每个服务占一个workID
//
// 3、generator发号异常降级：使用redis发号器，不区分serviceType
func (m *LeafManager) Generate(ctx context.Context, st ServiceType, sharded bool) (id int64, err error) {
	if m.disabled.Load() {
		return -1, ErrLeaseLost
	}
	id, err = m.generate(ctx, st, sharded)
	if err == nil {
		return id, nil
	}

	//降级
	if m.redisGenerator == nil {
		m.redisGenerator = NewRedisGenerator(m.rdb)
	}
	return m.redisGenerator.nextID(ctx, st)
}

func (m *LeafManager) GenerateRedisTest(ctx context.Context) (id int64, err error) {
	if m.redisGenerator == nil {
		m.redisGenerator = NewRedisGenerator(m.rdb)
	}
	return m.redisGenerator.nextID(ctx, 0)
}

func (m *LeafManager) generate(ctx context.Context, st ServiceType, sharded bool) (int64, error) {
	if m.disabled.Load() {
		return -1, ErrLeaseLost
	}
	if sharded && m.sharedGenerator != nil {
		return m.sharedGenerator.nextID(ctx, st)
	}

	return m.generator.nextID(ctx, st)
}

func (m *LeafManager) buildGenerator(ctx context.Context) error {
	workId := m.workerID
	if m.leaseAcquire(ctx) {
		if m.generator != nil {
			// 释放预留reservedWorkerId
			m.rdb.Del(ctx, fmt.Sprintf("%s:%d", reservedWorkerIdPrefixKey, workId))
		}
		m.generator = nil
		g, err := NewSharedGenerator(ctx, m.workerID)
		if err != nil {
			return err
		}
		m.sharedGenerator = g
		return nil
	}

	if !m.redisAcquire(ctx) {
		return ErrReservedWorkerIdUnavailable
	}

	//抢占失败启用预留reservedWorkerId，禁用分片
	m.sharedGenerator = nil
	g, err := NewGenerator(ctx, m.workerID)
	if err != nil {
		return err
	}
	m.generator = g
	return nil
}

// Ready 供 /readyz 健康检查调用
func (m *LeafManager) Ready() bool {
	return !m.disabled.Load()
}

// Run 是后台守护协程，监控 Held() 并负责重新抢占
func (m *LeafManager) run(ctx context.Context) {
	for {
		if err := m.watchUntilLost(ctx); err != nil {
			// ctx 被取消，正常退出
			return
		}

		// 检测到丢失所有权：先停发号，再抢占
		fmt.Println("lease lost, disabling ID generation")
		m.disabled.Store(true)

		if err := m.buildGenerator(ctx); err != nil {
			fmt.Println("reacquire failed, not work_id available")
			os.Exit(1) // 让 K8s 重启
		}

		fmt.Println("lease reacquired, resuming ID generation")
		m.disabled.Store(false)
	}
}

// 抢占lease获取workId，初始化generator
func (m *LeafManager) leaseAcquire(ctx context.Context) bool {
	backoff := 1 * time.Second
	for attempt := 1; attempt <= maxLeaseAcquireAttempts; attempt++ {
		// 每一轮遍历整个池子
		for i := 0; i < maxPoolSize; i++ {
			name := fmt.Sprintf("leaf-lease-id-%d\n", i)
			latch, err := kubelatch.New(kubelatch.Options{
				Namespace:     m.namespace,
				Name:          name,
				LeaseDuration: 30 * time.Second,
			})
			if err != nil {
				log.Printf("create latch %s: %v", name, err)
				continue
			}

			// 每次抢占用独立的短超时，避免卡在一个 Lease 上
			acquireCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err = latch.Acquire(acquireCtx)
			cancel()
			if err != nil {
				continue // 这个被占用，试下一个
			}

			// 抢占成功
			m.mu.Lock()
			m.latch = latch
			m.leaseName = name
			m.mu.Unlock()
			m.workerID = int64(i)

			return true
		}

		// 整轮都失败，退避
		log.Printf("reacquire attempt %d/%d failed, sleeping %v", attempt, maxLeaseAcquireAttempts, backoff)
		select {
		case <-ctx.Done():
			return false
		case <-time.After(backoff):
		}
		if backoff < 30*time.Second {
			backoff *= 2 // 指数退避，封顶 30s
		}
	}
	return false
}

// Acquire 尝试抢占一个兜底 ID
func (m *LeafManager) redisAcquire(ctx context.Context) bool {
	// 随机起点，避免所有 Pod 都从 41 开始抢
	start := rand.Intn(maxReservedWorkId - minReservedWorkId + 1)

	for i := 0; i <= maxReservedWorkId-minReservedWorkId; i++ {
		id := minReservedWorkId + (start+i)%(maxReservedWorkId-minReservedWorkId+1)
		key := fmt.Sprintf("%s:%d", reservedWorkerIdPrefixKey, id)

		_, err := m.rdb.Set(ctx, key, m.podUID, 5*time.Minute).Result()
		if err != nil {
			fmt.Printf("set nx %s: %v", key, err)
			continue
		}
		m.workerID = int64(id)
		return true
	}
	return false
}

// watchUntilLost 阻塞直到 Held()==false 或 ctx 取消 或 redis过期
func (m *LeafManager) watchUntilLost(ctx context.Context) error {
	if m.latch == nil {
		return nil
	}
	latchTicker := time.NewTicker(10 * time.Second)
	defer latchTicker.Stop()
	redisTicker := time.NewTicker(3 * time.Minute)
	defer redisTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-latchTicker.C:
			m.mu.Lock()
			latch := m.latch
			m.mu.Unlock()
			if latch == nil || !latch.Held() {
				return nil // 丢失所有权，返回让 Run 处理
			}
		case <-redisTicker.C:
			if m.generator != nil {
				key := fmt.Sprintf("%s:%d", reservedWorkerIdPrefixKey, m.workerID)
				// 检查 key 是否还是自己的
				val, err := m.rdb.Get(ctx, key).Result()
				if err != nil || val != m.podUID {
					// key 被抢走或过期了，停止发号
					return nil
				}
				// 续约
				m.rdb.Expire(ctx, key, 5*time.Minute)
			}
		}
	}
}

func (m *LeafManager) leasePreCheck() error {
	err := serviceListCheck()
	if err != nil {
		return err
	}

	return err
}

func UnpackID(id int64) (timestamp, serviceType, workerID, seq int64) {
	seq = id & 0x3FF             // 10 bit seq
	nodeID := (id >> 10) & 0xFFF // 12 bit nodeId
	serviceType, workerID = unpackNodeID(nodeID)
	timestamp = (id >> 22) + CustomEpoch.UnixMilli()
	log.Printf("[%d] id=%d  st=%d wid=%d seq=%d \n",
		timestamp, id, serviceType, workerID, seq)

	return timestamp, serviceType, workerID, seq
}
