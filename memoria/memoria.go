package main

import (
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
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

	mux := http.NewServeMux()

	instrucciones := make(map[uint][]string)

	mux.HandleFunc("/message", globals.RecibirMensaje)
	mux.HandleFunc("/instrucciones", funciones.HandleInstructionRequest(instrucciones))
	mux.HandleFunc("/newProcess", funciones.HandlerIniciarProceso(instrucciones))

	log.Println("Memoria iniciada en el puerto", variables.MemoryConfig.PortMemory)

	err := globals.IniciarServidor(variables.MemoryConfig.PortMemory, mux)
	if err != nil {
		log.Fatalf("Error al iniciar la Memoria: %v", err)
		return // o log.Fatal(err) o panic(err), según el caso
	}
}
