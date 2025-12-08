package benchmarks

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
)

func RunResourceBenchmarkGoroutines(kemName string, goroutines int, iterations int) {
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

	avg, thr, maxT, minT, p95 := GoroutinesBenchmark(kemName, goroutines, iterations)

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

func RunResourceBenchmarkHybrid(kemName string, poolSize int, tasks int) {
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

	avg, thr := HybridParallelBenchmark(kemName, poolSize, tasks)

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
