package main

import (
	"fmt"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func main() {
	// Iniciar configuración
	globals.IniciarConfig("config/cpuConfig.json", &variables.CPUConfig)

	fmt.Printf("Kernel Config: %v, %v, %v, %v, %v, %v, %v, %v, %v, %v, %v\n",
		variables.CPUConfig.Port_CPU,
		variables.CPUConfig.IpMemory,
		variables.CPUConfig.PortMemory,
		variables.CPUConfig.PortKernel,
		variables.CPUConfig.LogLevel,
		variables.CPUConfig.CacheEntries,
		variables.CPUConfig.CacheReplacement,
		variables.CPUConfig.CacheDelay,
		variables.CPUConfig.LogLevel,
		variables.CPUConfig.TlbReplacement,
		variables.CPUConfig.TlbEntries,
	)
}
