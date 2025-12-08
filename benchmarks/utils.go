package benchmarks

import (
	"sync"
	"time"
)

var randMutex sync.Mutex

func RandInt(n int) int {
	randMutex.Lock()
	defer randMutex.Unlock()
	return int(time.Now().UnixNano() % int64(n))
}

func CpuWork(size int) {
	if size <= 0 {
		return
	}

	iterations := size * 1000

	var sum uint64
	for i := 0; i < iterations; i++ {
		sum += uint64(i) * uint64(i)
	}
	_ = sum
}

func GetConcurrencyMetrics() []int {
	return []int{1, 5, 10, 20, 50, 100}
}

func GetResourceConcurrencyMetrics() []int {
	return []int{1, 10, 50}
}
