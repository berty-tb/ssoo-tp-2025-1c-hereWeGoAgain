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

	mux := http.NewServeMux()
	log.Println("Memoria iniciada en el puerto", variables.MemoryConfig.PortMemory)

	instrucciones := make(map[uint][]string)

	/*// Precarga de instrucciones de prueba
	instrucciones[1] = []string{
		"NOOP",    // PC = 0
		"IO 3000", // PC = 1
		"EXIT",    // PC = 2
	}

	//fmt.Println(instrucciones)*/ //saco la prueba para que no queden cosas hardcodeadas en el tag del check 1

	//--------ENDPOINTS--------//
	mux.HandleFunc("PUT /process", funciones.HandlerIniciarProceso(instrucciones))
	mux.HandleFunc("GET /instrucciones", funciones.HandleInstructionRequest(instrucciones))
	mux.HandleFunc("/message", globals.RecibirMensaje)

	//Iniciar servidor
	err := globals.IniciarServidor(variables.MemoryConfig.PortMemory, mux)
	if err != nil {
		log.Fatalf("Error al iniciar la Memoria: %v", err)
		return
	}
}
