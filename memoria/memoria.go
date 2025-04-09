package main

import (
	"fmt"

	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func main() {
	// Iniciar configuración
	globals.IniciarConfig("config/memoriaConfig.json", &variables.MemoryConfig)

	// Imprimir configuración
	fmt.Printf("Memoria Config: %v, %v, %v, %v, %v, %v, %v, %v, %v, %v\n",
		variables.MemoryConfig.PortMemory,
		variables.MemoryConfig.MemorySize,
		variables.MemoryConfig.PageSize,
		variables.MemoryConfig.EntriesPerPage,
		variables.MemoryConfig.NumberOfLevels,
		variables.MemoryConfig.MemoryDelay,
		variables.MemoryConfig.SwapfilePath,
		variables.MemoryConfig.SwapDelay,
		variables.MemoryConfig.LogLevel,
		variables.MemoryConfig.DumpPath,
	)
}
