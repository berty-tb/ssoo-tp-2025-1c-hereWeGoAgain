package main

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/paginacion"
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
	variables.UserMemory = &globals.UserMemory{
		Memory: make([]byte, variables.MemoryConfig.MemorySize),
	}

	fmt.Println(instrucciones)

	//--------ENDPOINTS--------//
	mux.HandleFunc("PUT /process", funciones.HandlerIniciarProceso(instrucciones))
	mux.HandleFunc("GET /instrucciones", funciones.HandleInstructionRequest(instrucciones))
	//Este endpoint lo vamos a necesitar si la creacion de paginas es on demand, si no nao nao amigao.
	mux.HandleFunc("GET /tabla-siguiente/{idTablaActual}/{entrada}", paginacion.HandleObtenerTabla)
	//TODO: mux.HandleFunc("POST /dump", funciones.HandleDumpProccess)

	//Iniciar servidor
	err := globals.IniciarServidor(variables.MemoryConfig.PortMemory, mux)
	if err != nil {
		log.Fatalf("Error al iniciar la Memoria: %v", err)
		return
	}
}
