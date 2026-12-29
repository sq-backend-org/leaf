package core

import (
	"context"
	"log"
)

type PackedRegistry struct {
	st         ServiceType
	wid        int64
	nid        int64
	reservedId int64
}

func NewRegistry(wid int64, st ServiceType) *PackedRegistry {
	nodeID := packNodeID(int64(st), wid)
	log.Printf("service_type: %v, work_id: %d, node_id: %d", st, wid, nodeID)
	return &PackedRegistry{st: st, wid: wid, nid: nodeID}
}

func (r *PackedRegistry) SetWorkId(wid int64) {
	r.wid = wid
}

// Acquire returns the configured node ID.
func (r *PackedRegistry) Acquire(_ context.Context) (int64, error) {
	return r.nid, nil
}

// Release is a no-op; the node ID is not reclaimed.
func (r *PackedRegistry) Release(_ context.Context) error {
	return nil
}

// 把 serviceType 和真实 workerId 打包成 nodeId
// 高4位业务类型，低8位:低6位worker，留两位预留位
func packNodeID(serviceType, workerID int64) int64 {
	return (serviceType << 6) | (workerID & 0x3F)
}

// 从 nodeId 拆出 serviceType 和 workerId
func unpackNodeID(nodeID int64) (serviceType, workerID int64) {
	return nodeID >> 6, nodeID & 0x3F
}
