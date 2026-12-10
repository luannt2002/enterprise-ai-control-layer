package commands

import (
	"fmt"
	"sync/atomic"
)

func (s *PGStore) failAuditInsertTimes(n int) {
	var left atomic.Int32
	left.Store(int32(n))
	s.beforeAuditInsert = func() error {
		if left.Add(-1) >= 0 {
			return fmt.Errorf("F2: INSERT audit bị từ chối giữa giao dịch")
		}
		return nil
	}
}
