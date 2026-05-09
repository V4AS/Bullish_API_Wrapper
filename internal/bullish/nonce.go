package bullish

import (
	"sync/atomic"
	"time"
)

type NonceManager struct {
	value atomic.Uint64
}

func NewNonceManager(start uint64) *NonceManager {
	n := &NonceManager{}
	if start == 0 {
		start = uint64(time.Now().UnixMicro())
	}
	n.value.Store(start)
	return n
}

func (n *NonceManager) Next() uint64 {
	return n.value.Add(1)
}
