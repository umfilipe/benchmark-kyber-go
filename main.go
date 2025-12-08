package main

/*
#cgo CFLAGS: -I/usr/local/include
#cgo LDFLAGS: -L/usr/local/lib -loqs -lcrypto -lssl
*/
import "C"

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"sync"
	"time"

	oqs "github.com/open-quantum-safe/liboqs-go/oqs"
)

var randMutex sync.Mutex

func randInt(n int) int {
	randMutex.Lock()
	defer randMutex.Unlock()
	return int(time.Now().UnixNano() % int64(n))
}

func cpuWork(size int) {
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

func mixedLoadBenchmark(kemName string, goroutines int, iterations int, maxWorkSize int) (avgTime, throughput, maxTime, minTime, p95 float64) {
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

				if randInt(100) < 50 {
					workSize := randInt(maxWorkSize)
					cpuWork(workSize)
				}
				// ---------------------------------------------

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

func runResourceBenchmarkGoroutines(kemName string, goroutines int, iterations int) {
	dir := "profiles"
	_ = os.MkdirAll(dir, 0755)

	cpuPath := filepath.Join(dir, fmt.Sprintf("%s_g%d.cpu.prof", kemName, goroutines))
	cpuF, err := os.Create(cpuPath)
	if err != nil {
		log.Printf("Couldn't create CPU profile file %s: %v", cpuPath, err)
	} else {
		if err := pprof.StartCPUProfile(cpuF); err != nil {
			log.Printf("StartCPUProfile failed: %v", err)
			cpuF.Close()
		} else {
			defer func() {
				pprof.StopCPUProfile()
				cpuF.Close()
			}()
		}
	}

	var memBefore, memAfter runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	avg, thr, maxT, minT, p95 := goroutinesBenchmark(kemName, goroutines, iterations)

	heapPath := filepath.Join(dir, fmt.Sprintf("%s_g%d.heap.prof", kemName, goroutines))
	if hf, err := os.Create(heapPath); err == nil {
		_ = pprof.WriteHeapProfile(hf)
		_ = hf.Close()
	} else {
		log.Printf("Couldn't create heap profile %s: %v", heapPath, err)
	}

	runtime.ReadMemStats(&memAfter)

	allocKB := float64(memAfter.Alloc-memBefore.Alloc) / 1024.0
	totalAllocKB := float64(memAfter.TotalAlloc-memBefore.TotalAlloc) / 1024.0
	sysKB := float64(memAfter.Sys-memBefore.Sys) / 1024.0
	numGCDelta := int(memAfter.NumGC - memBefore.NumGC)

	fmt.Printf("RESOURCE_GOROUTINES,%s,%d,%d,avg_ms,throughput_ops_s,max_ms,min_ms,p95_ms,alloc_kb,totalloc_kb,sys_kb,numgc\n",
		kemName, goroutines, iterations)
	fmt.Printf("RESOURCE_VALUES,%.4f,%.2f,%.4f,%.4f,%.4f,%.2f,%.2f,%.2f,%d\n",
		avg*1000, thr, maxT*1000, minT*1000, p95*1000,
		allocKB, totalAllocKB, sysKB, numGCDelta)
}

func runResourceBenchmarkHybrid(kemName string, poolSize int, tasks int) {
	dir := "profiles"
	_ = os.MkdirAll(dir, 0755)

	cpuPath := filepath.Join(dir, fmt.Sprintf("%s_pool%d.cpu.prof", kemName, poolSize))
	cpuF, err := os.Create(cpuPath)
	if err != nil {
		log.Printf("Couldn't create CPU profile file %s: %v", cpuPath, err)
	} else {
		if err := pprof.StartCPUProfile(cpuF); err != nil {
			log.Printf("StartCPUProfile failed: %v", err)
			cpuF.Close()
		} else {
			defer func() {
				pprof.StopCPUProfile()
				cpuF.Close()
			}()
		}
	}

	var memBefore, memAfter runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	avg, thr := hybridParallelBenchmark(kemName, poolSize, tasks)

	heapPath := filepath.Join(dir, fmt.Sprintf("%s_pool%d.heap.prof", kemName, poolSize))
	if hf, err := os.Create(heapPath); err == nil {
		_ = pprof.WriteHeapProfile(hf)
		_ = hf.Close()
	} else {
		log.Printf("Couldn't create heap profile %s: %v", heapPath, err)
	}

	runtime.ReadMemStats(&memAfter)

	allocKB := float64(memAfter.Alloc-memBefore.Alloc) / 1024.0
	totalAllocKB := float64(memAfter.TotalAlloc-memBefore.TotalAlloc) / 1024.0
	sysKB := float64(memAfter.Sys-memBefore.Sys) / 1024.0
	numGCDelta := int(memAfter.NumGC - memBefore.NumGC)

	fmt.Printf("RESOURCE_HYBRID,%s,%d,%d,avg_ms,throughput_ops_s,alloc_kb,totalloc_kb,sys_kb,numgc\n",
		kemName, poolSize, tasks)
	fmt.Printf("RESOURCE_VALUES,%.4f,%.2f,%.2f,%.2f,%.2f,%d\n",
		avg*1000, thr,
		allocKB, totalAllocKB, sysKB, numGCDelta)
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

	fmt.Println("\nBenchmark Kyber de Carga Mista (CPU-Bound, Média de 100 execuções):")
	fmt.Println("kem,goroutines,iterations,maxWorkSize,avg_ms,throughput_ops_s,max_ms,min_ms,p95_ms")

	mixedKemNames := []string{"Kyber512", "Kyber768", "Kyber1024"}
	mixedConcurrencyLevels := []int{10, 50}
	mixedMaxWorkSize := 1000
	mixedIterations := 50

	for _, kem := range mixedKemNames {
		for _, g := range mixedConcurrencyLevels {
			var sumAvg, sumThr, sumMax, sumMin, sumP95 float64
			for r := 0; r < repeats; r++ {
				avg, thr, maxT, minT, p95 := mixedLoadBenchmark(kem, g, mixedIterations, mixedMaxWorkSize)
				sumAvg += avg
				sumThr += thr
				sumMax += maxT
				sumMin += minT
				sumP95 += p95
			}
			fmt.Printf("%s,%d,%d,%d,%.4f,%.2f,%.4f,%.4f,%.4f\n",
				kem, g, mixedIterations, mixedMaxWorkSize,
				(sumAvg/float64(repeats))*1000,
				sumThr/float64(repeats),
				(sumMax/float64(repeats))*1000,
				(sumMin/float64(repeats))*1000,
				(sumP95/float64(repeats))*1000)
		}
	}

	fmt.Println("\nResource-usage benchmarks (pprof cpu + heap, and MemStats deltas):")
	resourceKemNames := []string{"Kyber512", "Kyber768", "Kyber1024"}
	resourceConcurrency := []int{1, 5, 10, 20, 50, 100}
	resourcePoolSizes := []int{1, 5, 10, 20, 50, 100}
	resourceIterations := 200
	resourceTasks := 500

	for _, kem := range resourceKemNames {
		for _, g := range resourceConcurrency {
			runResourceBenchmarkGoroutines(kem, g, resourceIterations)
		}
	}

	for _, kem := range resourceKemNames {
		for _, pool := range resourcePoolSizes {
			runResourceBenchmarkHybrid(kem, pool, resourceTasks)
		}
	}
}
