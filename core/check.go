package core

import (
	"fmt"
	"os"
)

func generatorCheck(workerID int64) error {
	if workerID < 0 || workerID > maxReservedWorkId || workerID < minReservedWorkId {
		fmt.Printf("invalid work_id%d", workerID)
		return ErrReservedWorkIdInvalid
	}
	return serviceListCheck()
}

func shardedGeneratorCheck(workerID int64) error {
	if workerID < 0 || workerID > maxShardedWorkId {
		return ErrShardedWorkIdInvalid
	}
	return serviceListCheck()
}

func serviceListCheck() error {
	for _, st := range serviceTypeList {
		if st < 0 || st > maxServiceType {
			fmt.Printf("invalid service type %d", st)
			return ErrServiceTypeInvalid
		}
	}
	return nil
}

func getEnv(key string) string {
	return os.Getenv(key)
}
