package main

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	logs.ConfigurarLogger("cpu.log")
	// Iniciar configuración
	globals.IniciarConfig("config/cpuConfig.json", &variables.CPUConfig)

	log.Printf("Kernel Config: %v, %v, %v, %v, %v, %v, %v, %v, %v, %v, %v\n",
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

	globals.EnviarMensaje(variables.CPUConfig.IpMemory, variables.CPUConfig.PortMemory, "Hola desde CPU")
	globals.EnviarMensaje(variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel, "Hola desde CPU")
}
