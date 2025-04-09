package main

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	logs.ConfigurarLogger("memoria.log")
	// Iniciar configuración
	globals.IniciarConfig("config/memoriaConfig.json", &variables.MemoryConfig)

	// Imprimir configuración
	log.Printf("Memoria Config: %v, %v, %v, %v, %v, %v, %v, %v, %v, %v\n",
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
