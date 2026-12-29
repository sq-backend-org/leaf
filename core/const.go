package core

import "time"

type ServiceType int64

const (
	ServiceUnknown ServiceType = iota
	ServiceOrder
	ServicePayment
	ServiceStock
	ServiceUser
	ServiceECS
	ServiceEBS
	ServiceNET
	ServiceOther

	maxShardedWorkId         = 3
	maxServiceType           = 15
	maxLeaseAcquireAttempts  = 10
	maxGeneratorShardedCount = 10
	maxPoolSize              = 4

	minReservedWorkId = 40
	maxReservedWorkId = 63

	namespaceLeafOperator = "leaf-operator-system"

	reservedWorkerIdPrefixKey = "leaf:reserved-worker-id"
	reservedIdKey             = "leaf:reserved-id"
)

var (
	// CustomEpoch 自定义起始时间为 2026-12-01 00:00:00 UTC
	CustomEpoch     = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	serviceTypeList = []ServiceType{ServiceUnknown, ServiceOrder, ServicePayment, ServiceStock, ServiceUser, ServiceECS, ServiceEBS, ServiceNET, ServiceOther}
)
