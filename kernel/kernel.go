package main

import (
	"fmt"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func main() {
	// Iniciar configuración
	globals.IniciarConfig("config/kernelConfig.json", &variables.KernelConfig)

	fmt.Printf("Kernel Config: %v, %v, %v, %v, %v, %v\n",
		variables.KernelConfig.IpMemory,
		variables.KernelConfig.PortMemory,
		variables.KernelConfig.PortKernel,
		variables.KernelConfig.LogLevel,
		variables.KernelConfig.SchedulerAlgorithm,
		variables.KernelConfig.SuspensionTime,
	)
}
