package main

/*
#cgo CFLAGS: -I/usr/local/include
#cgo LDFLAGS: -L/usr/local/lib -loqs -lcrypto -lssl
*/
import "C"

import (
	"fmt"

	"benchmark-kyber-go/benchmarks"
)

func main() {
	kemNames := []string{"Kyber512", "Kyber768", "Kyber1024"}

	concurrencyLevels := benchmarks.GetConcurrencyMetrics()
	resourceConcurrency := benchmarks.GetResourceConcurrencyMetrics()
	resourcePoolSizes := benchmarks.GetResourceConcurrencyMetrics()

	iterations := 50
	repeats := 100

	// --- 1. Benchmark Kyber padrão (Encap + Decap) - Chama função de scalability.go ---
	fmt.Println("Benchmark Kyber padrão (média de 100 execuções):")
	fmt.Println("kem,goroutines,iterations,avg_ms,throughput_ops_s,max_ms,min_ms,p95_ms")

	for _, kem := range kemNames {
		for _, g := range concurrencyLevels {
			var sumAvg, sumThr, sumMax, sumMin, sumP95 float64
			for r := 0; r < repeats; r++ {
				// Chama GoroutinesBenchmark de scalability.go
				avg, thr, maxT, minT, p95 := benchmarks.GoroutinesBenchmark(kem, g, iterations)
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

	// --- 2. Benchmark Kyber com paralelismo híbrido (Encap + Decap) - Chama função de scalability.go ---
	fmt.Println("\nBenchmark Kyber com paralelismo híbrido (média de 100 execuções):")
	fmt.Println("kem,poolSize,tasks,avg_ms,throughput_ops_s")

	tasks := 500
	for _, kem := range kemNames {
		for _, pool := range concurrencyLevels {
			var sumAvg, sumThr float64
			for r := 0; r < repeats; r++ {
				// Chama HybridParallelBenchmark de scalability.go
				avg, thr := benchmarks.HybridParallelBenchmark(kem, pool, tasks)
				sumAvg += avg
				sumThr += thr
			}
			fmt.Printf("%s,%d,%d,%.4f,%.2f\n",
				kem, pool, tasks,
				(sumAvg/float64(repeats))*1000,
				sumThr/float64(repeats))
		}
	}

	// --- 3. Benchmark Kyber de Carga Mista (Encap + Decap + CPU Work) ---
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
				// Chama MixedLoadBenchmark de mixedload.go
				avg, thr, maxT, minT, p95 := benchmarks.MixedLoadBenchmark(kem, g, mixedIterations, mixedMaxWorkSize)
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

	// --- 4. Benchmark de Performance Criptográfica (Operações Isoladas e Variáveis) ---
	opRepeats := 100
	iterationCounts := []int{1, 50, 100, 500, 1000}
	opTypes := []string{"KeyGen", "Encap", "Decap"}

	fmt.Println("\nBenchmark de Performance Criptográfica (KeyGen, Encap e Decap Isolados):")
	fmt.Println("kem,operation,iterations_per_run,avg_us")

	for _, kem := range kemNames {
		for _, op := range opTypes {
			runs := iterationCounts
			if op == "KeyGen" {
				runs = []int{1000}
			}

			for _, runIterations := range runs {
				var sumAvgTime float64
				for r := 0; r < opRepeats; r++ {
					// Chama SingleOpBenchmark de isolatedops.go
					avgNs := benchmarks.SingleOpBenchmark(op, kem, runIterations)
					sumAvgTime += avgNs
				}

				finalAvgUs := (sumAvgTime / float64(opRepeats)) / 1000.0

				fmt.Printf("%s,%s,%d,%.4f\n",
					kem, op, runIterations, finalAvgUs)
			}
		}
	}

	// --- 5. Uso de Recursos (pprof cpu + heap, and MemStats deltas) - Chama função de resources.go ---
	fmt.Println("\nResource-usage benchmarks (pprof cpu + heap, and MemStats deltas):")
	resourceIterations := 200
	resourceTasks := 500

	for _, kem := range kemNames {
		for _, g := range resourceConcurrency {
			// Chama RunResourceBenchmarkGoroutines de resources.go
			benchmarks.RunResourceBenchmarkGoroutines(kem, g, resourceIterations)
		}
	}

	for _, kem := range kemNames {
		for _, pool := range resourcePoolSizes {
			// Chama RunResourceBenchmarkHybrid de resources.go
			benchmarks.RunResourceBenchmarkHybrid(kem, pool, resourceTasks)
		}
	}
}
