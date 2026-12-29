package core

import (
	"context"
	"testing"
)

func TestPackUnpackNodeID(t *testing.T) {
	for _, st := range serviceTypeList {
		for _, wid := range []int64{0, 1, 39, 40, 63} {
			nid := packNodeID(int64(st), wid)
			gotSt, gotWid := unpackNodeID(nid)
			if gotSt != int64(st) || gotWid != wid {
				t.Fatalf("pack/unpack 不一致: st=%d wid=%d => nid=%d, 得到 st=%d wid=%d",
					st, wid, nid, gotSt, gotWid)
			}
			if nid < 0 || nid > 0xFFF {
				t.Fatalf("nodeID 超出 12 位范围: %d", nid)
			}
		}
	}
}

func TestPackNodeIDWorkerMask(t *testing.T) {
	// workerID 只取低 6 位
	if got, want := packNodeID(0, 64), packNodeID(0, 0); got != want {
		t.Fatalf("workerID 未按 6 位截断: got=%d want=%d", got, want)
	}
}

func TestNewRegistry(t *testing.T) {
	r := NewRegistry(41, ServiceOrder)
	if r.st != ServiceOrder || r.wid != 41 {
		t.Fatalf("字段未按参数初始化: %+v", r)
	}

	nid, err := r.Acquire(context.Background())
	if err != nil {
		t.Fatalf("Acquire 返回错误: %v", err)
	}
	if nid != packNodeID(int64(ServiceOrder), 41) {
		t.Fatalf("Acquire 返回值错误: got=%d", nid)
	}

	// Acquire 多次结果稳定
	again, _ := r.Acquire(context.Background())
	if again != nid {
		t.Fatalf("Acquire 结果不稳定: %d != %d", again, nid)
	}

	if err := r.Release(context.Background()); err != nil {
		t.Fatalf("Release 应为空实现, got err=%v", err)
	}

	r.SetWorkId(42)
	if r.wid != 42 {
		t.Fatalf("SetWorkId 未生效: %d", r.wid)
	}
}
