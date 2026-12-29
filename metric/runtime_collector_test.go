package metric

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestSanitizeMetricName(t *testing.T) {
	cases := map[string]string{
		"/sched/goroutines:goroutines": "_sched_goroutines_goroutines",
		"/gc/pauses:seconds":           "_gc_pauses_seconds",
		"abc_123":                      "abc_123",
		"1abc":                         "_abc", // 首字符为数字时替换
		"":                             "",
	}
	for in, want := range cases {
		if got := sanitizeMetricName(in); got != want {
			t.Fatalf("sanitizeMetricName(%q)=%q, 期望 %q", in, got, want)
		}
	}
}

func TestCollectorDescribe(t *testing.T) {
	c := NewRuntimeMetricsCollector()
	ch := make(chan *prometheus.Desc, len(metricNames))
	go func() {
		c.Describe(ch)
		close(ch)
	}()

	n := 0
	for range ch {
		n++
	}
	if n != len(metricNames) {
		t.Fatalf("Describe 输出 %d 个 desc, 期望 %d", n, len(metricNames))
	}
}

func TestCollectorCollect(t *testing.T) {
	reg := prometheus.NewRegistry()
	reg.MustRegister(NewRuntimeMetricsCollector())

	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	if len(families) == 0 {
		t.Fatal("未采集到任何运行时指标")
	}

	// 至少能采到 goroutine 总数
	var found bool
	for _, f := range families {
		if f.GetName() == "_sched_goroutines_goroutines" {
			found = true
			if len(f.GetMetric()) == 0 || f.GetMetric()[0].GetGauge().GetValue() <= 0 {
				t.Fatalf("goroutine 指标值异常: %+v", f.GetMetric())
			}
		}
	}
	if !found {
		t.Fatal("缺少 goroutine 总数指标")
	}
}
