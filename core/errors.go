package core

import "errors"

const (
	LeaseLost                   = "LeaseLost"
	WorkIdInvalid               = "WorkIdInvalid"
	WorkIdUnavailable           = "WorkIdUnavailable"
	ShardedWorkIdInvalid        = "ShardedWorkIdInvalid"
	ReservedWorkIdInvalid       = "ReservedWorkIdInvalid"
	ServiceTypeInvalid          = "ServiceTypeInvalid"
	LeasePoolSizeInvalid        = "LeasePoolSizeInvalid"
	LeaseAcquireMissing         = "LeaseAcquireMissing"
	ReservedWorkerIdUnavailable = "ReservedWorkerIdUnavailable"
	RedisSegmentError           = "RedisSegmentError"
	ErrNoFallbackID
)

var (
	ErrLeaseLost                   = errors.New(LeaseLost)
	ErrWorkIdInvalid               = errors.New(WorkIdInvalid)
	ErrWorkIdUnavailable           = errors.New(WorkIdUnavailable)
	ErrShardedWorkIdInvalid        = errors.New(ShardedWorkIdInvalid)
	ErrReservedWorkIdInvalid       = errors.New(ReservedWorkIdInvalid)
	ErrServiceTypeInvalid          = errors.New(ServiceTypeInvalid)
	ErrLeasePoolSizeInvalid        = errors.New(LeasePoolSizeInvalid)
	ErrLeaseAcquireMissing         = errors.New(LeaseAcquireMissing)
	ErrReservedWorkerIdUnavailable = errors.New(ReservedWorkerIdUnavailable)
	ErrRedisSegmentError           = errors.New(RedisSegmentError)
	ErrClockBackward               = errors.New("clock moved backward")
)
