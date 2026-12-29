package metric

import (
	"math"
	"runtime/metrics"
	"strings"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

var metricNames = []string{
	//"/sched/goroutines:goroutines",
	//"/memory/classes/os-stacks:bytes",
	//"/gc/heap/allocs:bytes",
	//"/memory/classes/heap/objects:bytes",
	//"/gc/heap/goal:bytes",

	// Goroutine 状态（Go 1.26+ 才有细分状态，旧版本看总数）
	"/sched/goroutines:goroutines",
	"/sched/goroutines/runnable:goroutines",  // 等 CPU
	"/sched/goroutines/waiting:goroutines",   // 等锁/channel/IO
	"/sched/goroutines/not-in-go:goroutines", // 卡在 syscall

	// 调度延迟（比 CPU 更早反映过载）
	"/sched/latencies:seconds", // 直方图，看 P99

	// GC 压力
	"/gc/cycles/total:gc-cycles",
	"/gc/pauses:seconds",    // 直方图，看 GC 暂停分布
	"/gc/heap/allocs:bytes", // 累计分配速率

	// 堆与内存
	"/memory/classes/heap/objects:bytes",
	"/memory/classes/heap/free:bytes",
}

type RuntimeMetricsCollector struct {
	samples []metrics.Sample
	descs   []*prometheus.Desc
	values  []float64 // 预分配，锁内拷贝用
	mu      sync.Mutex
}

func NewRuntimeMetricsCollector() *RuntimeMetricsCollector {
	c := &RuntimeMetricsCollector{
		samples: make([]metrics.Sample, len(metricNames)),
		descs:   make([]*prometheus.Desc, len(metricNames)),
		values:  make([]float64, len(metricNames)),
	}
	for i, name := range metricNames {
		c.samples[i].Name = name // 只填一次
		c.descs[i] = prometheus.NewDesc(
			sanitizeMetricName(name),
			"runtime/metrics "+name,
			nil, nil,
		)
	}
	return c
}

func (c *RuntimeMetricsCollector) Describe(ch chan<- *prometheus.Desc) {
	for _, d := range c.descs {
		ch <- d
	}
}

func (c *RuntimeMetricsCollector) Collect(ch chan<- prometheus.Metric) {
	c.mu.Lock()
	metrics.Read(c.samples) // 原地覆盖 Value
	for i := range c.samples {
		if c.samples[i].Value.Kind() == metrics.KindUint64 {
			c.values[i] = float64(c.samples[i].Value.Uint64())
		} else {
			c.values[i] = math.NaN() // 或标记为无效
		}
	}
	c.mu.Unlock() // 持锁时间最小化

	for i := range c.values {
		if math.IsNaN(c.values[i]) {
			continue
		}
		ch <- prometheus.MustNewConstMetric(
			c.descs[i], prometheus.GaugeValue, c.values[i],
		)
	}
}

func sanitizeMetricName(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for i, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_' || (i > 0 && r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}
