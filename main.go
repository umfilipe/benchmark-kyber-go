package main

/*
#cgo CFLAGS: -I/usr/local/include
#cgo LDFLAGS: -L/usr/local/lib -loqs -lcrypto -lssl
*/
import "C"

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"benchmark-kyber-go/benchmarks"
)

var kemNames = []string{"Kyber512", "Kyber768", "Kyber1024"}

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("1. Escalabilidade (Padrão e Híbrido)")
		fmt.Println("2. Carga Mista (CPU-Bound)")
		fmt.Println("3. Performance Criptográfica")
		fmt.Println("4. Uso de Recursos")
		fmt.Println("0. Sair")
		fmt.Print("Escolha uma opção: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		choice, err := strconv.Atoi(input)
		if err != nil || choice < 0 || choice > 4 {
			fmt.Println("Opção inválida.")
			continue
		}

		if choice == 0 {
			fmt.Println("👋 Encerrando o programa de benchmark.")
			break
		}

		fmt.Println("\nIniciando o benchmark...")
		startTime := time.Now()

		switch choice {
		case 1:
			runScalabilityBenchmarks()
		case 2:
			runMixedLoadBenchmark()
		case 3:
			runIsolatedOpsBenchmark()
		case 4:
			runResourceBenchmarks()
		}

		elapsedTime := time.Since(startTime)
		fmt.Printf("\n✅ Benchmark Concluído em: %s\n", elapsedTime)
	}
}

func runScalabilityBenchmarks() {
	concurrencyLevels := benchmarks.GetConcurrencyMetrics()
	iterations := 50
	repeats := 100
	tasks := 500

	fmt.Println("\n--- 1. Benchmark Kyber padrão (Média de 100 execuções) ---")
	fmt.Println("kem,goroutines,iterations,avg_ms,throughput_ops_s,max_ms,min_ms,p95_ms")

	for _, kem := range kemNames {
		for _, g := range concurrencyLevels {
			var sumAvg, sumThr, sumMax, sumMin, sumP95 float64
			for r := 0; r < repeats; r++ {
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

	fmt.Println("\n--- 2. Benchmark Kyber com paralelismo híbrido (Média de 100 execuções) ---")
	fmt.Println("kem,poolSize,tasks,avg_ms,throughput_ops_s")

	for _, kem := range kemNames {
		for _, pool := range concurrencyLevels {
			var sumAvg, sumThr float64
			for r := 0; r < repeats; r++ {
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
}

func runMixedLoadBenchmark() {
	repeats := 100
	mixedKemNames := kemNames
	mixedConcurrencyLevels := []int{1, 50, 100, 500}
	mixedMaxWorkSize := 1000
	mixedIterations := 50

	fmt.Println("\n--- Benchmark Kyber de Carga Mista (CPU-Bound, Média de 100 execuções) ---")
	fmt.Println("kem,goroutines,iterations,maxWorkSize,avg_ms,throughput_ops_s,max_ms,min_ms,p95_ms")

	for _, kem := range mixedKemNames {
		for _, g := range mixedConcurrencyLevels {
			var sumAvg, sumThr, sumMax, sumMin, sumP95 float64
			for r := 0; r < repeats; r++ {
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
}

func runIsolatedOpsBenchmark() {
	opRepeats := 100
	iterationCounts := []int{1, 50, 100, 500, 1000}
	opTypes := []string{"KeyGen", "Encap", "Decap"}

	fmt.Println("\n--- Benchmark de Performance Criptográfica (KeyGen, Encap e Decap Isolados) ---")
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
					avgNs := benchmarks.SingleOpBenchmark(op, kem, runIterations)
					sumAvgTime += avgNs
				}

				finalAvgUs := (sumAvgTime / float64(opRepeats)) / 1000.0

				fmt.Printf("%s,%s,%d,%.4f\n",
					kem, op, runIterations, finalAvgUs)
			}
		}
	}
}

func runResourceBenchmarks() {
	resourceConcurrency := benchmarks.GetResourceConcurrencyMetrics()
	resourcePoolSizes := benchmarks.GetResourceConcurrencyMetrics()
	resourceIterations := 200
	resourceTasks := 500

	fmt.Println("\n--- Benchmarks de Uso de Recursos (pprof cpu + heap, and MemStats deltas) ---")

	fmt.Println("\n[GOROUTINES]")
	for _, kem := range kemNames {
		for _, g := range resourceConcurrency {
			benchmarks.RunResourceBenchmarkGoroutines(kem, g, resourceIterations)
		}
	}

	fmt.Println("\n[HYBRID PARALLELISM]")
	for _, kem := range kemNames {
		for _, pool := range resourcePoolSizes {
			benchmarks.RunResourceBenchmarkHybrid(kem, pool, resourceTasks)
		}
	}
}
