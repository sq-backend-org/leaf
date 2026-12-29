package core

import (
	"errors"
	"os"
	"testing"
)

func TestGeneratorCheck(t *testing.T) {
	// 合法区间 [40, 63]
	for _, wid := range []int64{minReservedWorkId, 50, maxReservedWorkId} {
		if err := generatorCheck(wid); err != nil {
			t.Fatalf("workerID=%d 应合法, got err=%v", wid, err)
		}
	}

	// 非法区间：负数、分片区间、越界
	for _, wid := range []int64{-1, 0, 39, 64} {
		err := generatorCheck(wid)
		if !errors.Is(err, ErrReservedWorkIdInvalid) {
			t.Fatalf("workerID=%d 应返回 ErrReservedWorkIdInvalid, got %v", wid, err)
		}
	}
}

func TestShardedGeneratorCheck(t *testing.T) {
	for _, wid := range []int64{0, 1, maxShardedWorkId} {
		if err := shardedGeneratorCheck(wid); err != nil {
			t.Fatalf("workerID=%d 应合法, got err=%v", wid, err)
		}
	}
	for _, wid := range []int64{-1, maxShardedWorkId + 1} {
		err := shardedGeneratorCheck(wid)
		if !errors.Is(err, ErrShardedWorkIdInvalid) {
			t.Fatalf("workerID=%d 应返回 ErrShardedWorkIdInvalid, got %v", wid, err)
		}
	}
}

func TestServiceListCheck(t *testing.T) {
	// 默认 serviceTypeList 全部合法
	if err := serviceListCheck(); err != nil {
		t.Fatalf("serviceTypeList 应合法, got err=%v", err)
	}

	old := serviceTypeList
	defer func() { serviceTypeList = old }()

	serviceTypeList = []ServiceType{ServiceOrder, maxServiceType + 1}
	if err := serviceListCheck(); !errors.Is(err, ErrServiceTypeInvalid) {
		t.Fatalf("应返回 ErrServiceTypeInvalid, got %v", err)
	}

	serviceTypeList = []ServiceType{ServiceOrder, -1}
	if err := serviceListCheck(); !errors.Is(err, ErrServiceTypeInvalid) {
		t.Fatalf("负数 serviceType 应返回 ErrServiceTypeInvalid, got %v", err)
	}
}

func TestGetEnv(t *testing.T) {
	const key = "LEAF_TEST_ENV_KEY"
	if got := getEnv(key); got != "" {
		t.Fatalf("未设置的 env 应为空, got %q", got)
	}

	os.Setenv(key, "value")
	defer os.Unsetenv(key)
	if got := getEnv(key); got != "value" {
		t.Fatalf("env 读取错误: %q", got)
	}
}
