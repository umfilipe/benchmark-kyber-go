package main

/*
#cgo CFLAGS: -I/usr/local/include
#cgo LDFLAGS: -L/usr/local/lib -loqs -lcrypto -lssl
*/
import "C"

import (
	"fmt"
	"log"
	"runtime"
	"sync"
	"time"

	oqs "github.com/open-quantum-safe/liboqs-go/oqs"
)

func goroutinesBenchmark(kemName string, goroutines int, iterations int) (avgTime, throughput, maxTime, minTime, p95 float64) {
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

func hybridParallelBenchmark(kemName string, poolSize int, tasks int) (avgTime, throughput float64) {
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
					log.Printf("Erro no EncapSecret: %v", err)
					continue
				}

				_, err = kem.DecapSecret(ciphertext)
				if err != nil {
					log.Printf("Erro no DecapSecret: %v", err)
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
		log.Println("Nenhuma tarefa foi concluída com sucesso.")
		return 0, 0
	}

	avgTime = sum / float64(count)
	throughput = float64(count) / totalElapsed
	return
}

func main() {
	kemNames := []string{"Kyber512", "Kyber768", "Kyber1024"}
	concurrencyLevels := []int{1, 5, 10, 20, 50, 100}
	iterations := 50
	repeats := 100
	fmt.Println("Benchmark Kyber padrão (média de 100 execuções):")
	fmt.Println("kem,goroutines,iterations,avg_ms,throughput_ops_s,max_ms,min_ms,p95_ms")

	for _, kem := range kemNames {
		for _, g := range concurrencyLevels {
			var sumAvg, sumThr, sumMax, sumMin, sumP95 float64
			for r := 0; r < repeats; r++ {
				avg, thr, maxT, minT, p95 := goroutinesBenchmark(kem, g, iterations)
				sumAvg += avg
				sumThr += thr
				sumMax += maxT
				sumMin += minT
				sumP95 += p95
			}
			fmt.Printf("%s,%d,%d,%.4f,%.2f,%.4f,%.4f,%.4f\n",
				kem, g, iterations,
				(sumAvg/float64(repeats))*1000,
				sumThr/float64(repeats),
				(sumMax/float64(repeats))*1000,
				(sumMin/float64(repeats))*1000,
				(sumP95/float64(repeats))*1000)
		}
	}

	fmt.Println("\nBenchmark Kyber com paralelismo híbrido (média de 100 execuções):")
	fmt.Println("kem,poolSize,tasks,avg_ms,throughput_ops_s")

	for _, kem := range kemNames {
		for _, pool := range []int{1, 5, 10, 20, 50, 100} {
			var sumAvg, sumThr float64
			for r := 0; r < repeats; r++ {
				avg, thr := hybridParallelBenchmark(kem, pool, 500)
				sumAvg += avg
				sumThr += thr
			}
			fmt.Printf("%s,%d,%d,%.4f,%.2f\n",
				kem, pool, 500,
				(sumAvg/float64(repeats))*1000,
				sumThr/float64(repeats))
		}
	}
}
