package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	cpuCores := 8
	ramGB := 32
	if len(os.Args) > 1 {
		cpuCores, _ = strconv.Atoi(os.Args[1])
	}
	if len(os.Args) > 2 {
		ramGB, _ = strconv.Atoi(os.Args[2])
	}
	fmt.Printf("Capacity Planner\n")
	fmt.Printf("================\n")
	fmt.Printf("Available: %d CPU cores, %d GB RAM\n\n", cpuCores, ramGB)
	configs := []struct {
		Name string
		CPU  float64
		RAM  float64
	}{
		{"small", 0.5, 0.5},
		{"medium", 1.0, 1.0},
		{"large", 2.0, 4.0},
		{"xlarge", 4.0, 8.0},
	}
	for _, c := range configs {
		maxCPU := int(math.Floor(float64(cpuCores) / c.CPU))
		maxRAM := int(math.Floor(float64(ramGB) / c.RAM))
		max := maxCPU
		if maxRAM < max {
			max = maxRAM
		}
		fmt.Printf("  %-10s: %d instances (CPU limit=%d, RAM limit=%d)\n", c.Name, max, maxCPU, maxRAM)
	}
}