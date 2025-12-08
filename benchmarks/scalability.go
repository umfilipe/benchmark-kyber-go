package benchmarks

import (
	"runtime"
	"sync"
	"time"

	oqs "github.com/open-quantum-safe/liboqs-go/oqs"
)

// GoroutinesBenchmark mede o ciclo completo Encap+Decap com concorrência GOMAXPROCS.
// Retorna avgTime, throughput, maxTime, minTime, p95 em segundos.
func GoroutinesBenchmark(kemName string, goroutines int, iterations int) (avgTime, throughput, maxTime, minTime, p95 float64) {
	runtime.GOMAXPROCS(runtime.NumCPU())

	kem := oqs.KeyEncapsulation{}
	if err := kem.Init(kemName, nil); err != nil {
		panic(err)
	}
	defer kem.Clean()

	publicKey, _ := kem.GenerateKeyPair()

	var wg sync.WaitGroup
	wg.Add(goroutines)

	times := make([]float64, goroutines*iterations)
	index := 0
	mutex := sync.Mutex{}

	startAll := time.Now()
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				start := time.Now()

				ciphertext, _, err := kem.EncapSecret(publicKey)
				if err != nil {
					panic(err)
				}
				_, err = kem.DecapSecret(ciphertext)
				if err != nil {
					panic(err)
				}

				elapsed := time.Since(start).Seconds()
				mutex.Lock()
				times[index] = elapsed
				index++
				mutex.Unlock()
			}
		}()
	}
	wg.Wait()
	totalElapsed := time.Since(startAll).Seconds()

	sum := 0.0
	maxTime = -1.0
	minTime = 1e9
	for _, t := range times {
		sum += t
		if t > maxTime {
			maxTime = t
		}
		if t < minTime {
			minTime = t
		}
	}
	avgTime = sum / float64(len(times))
	throughput = float64(len(times)) / totalElapsed

	sorted := make([]float64, len(times))
	copy(sorted, times)
	for i := 0; i < len(sorted)-1; i++ {
		for j := 0; j < len(sorted)-i-1; j++ {
			if sorted[j] > sorted[j+1] {
				sorted[j], sorted[j+1] = sorted[j+1], sorted[j]
			}
		}
	}
	p95Index := int(float64(len(sorted)) * 0.95)
	if p95Index >= len(sorted) {
		p95Index = len(sorted) - 1
	}
	p95 = sorted[p95Index]

	return
}

// HybridParallelBenchmark mede o ciclo completo Encap+Decap usando um pool fixo de workers.
// Retorna avgTime e throughput em segundos.
func HybridParallelBenchmark(kemName string, poolSize int, tasks int) (avgTime, throughput float64) {
	runtime.GOMAXPROCS(runtime.NumCPU())

	kem := oqs.KeyEncapsulation{}
	if err := kem.Init(kemName, nil); err != nil {
		panic(err)
	}
	defer kem.Clean()

	publicKey, _ := kem.GenerateKeyPair()

	taskCh := make(chan int, tasks)
	results := make(chan float64, tasks)

	var wg sync.WaitGroup
	for w := 0; w < poolSize; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range taskCh {
				start := time.Now()

				ciphertext, _, err := kem.EncapSecret(publicKey)
				if err != nil {
					// logs should remain local for debugging
					// log.Printf("Erro no EncapSecret: %v", err)
					continue
				}

				_, err = kem.DecapSecret(ciphertext)
				if err != nil {
					// log.Printf("Erro no DecapSecret: %v", err)
					continue
				}
				results <- time.Since(start).Seconds()
			}
		}()
	}

	startTotal := time.Now()
	for i := 0; i < tasks; i++ {
		taskCh <- i
	}
	close(taskCh)

	wg.Wait()
	close(results)
	totalElapsed := time.Since(startTotal).Seconds()

	sum := 0.0
	count := 0
	for t := range results {
		sum += t
		count++
	}

	if count == 0 {
		// log.Println("Nenhuma tarefa foi concluída com sucesso.")
		return 0, 0
	}

	avgTime = sum / float64(count)
	throughput = float64(count) / totalElapsed
	return
}
