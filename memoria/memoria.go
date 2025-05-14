package main

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/memoria/handlers"

	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	logs.ConfigurarLogger("memoria.log")
	globals.IniciarConfig("config/memoriaConfig.json", &variables.MemoryConfig)

	mux := http.NewServeMux()
	log.Println("Memoria iniciada en el puerto", variables.MemoryConfig.PortMemory)

	variables.UserMemory = &globals.UserMemory{
		Memory: make([]byte, variables.MemoryConfig.MemorySize),
	}

	variables.BitMap = make([]bool, variables.MemoryConfig.MemorySize/variables.MemoryConfig.PageSize)

	err := funciones.InitSwap()
	if err != nil {
		return
	}
	fmt.Println(variables.Instrucciones)

	//--------ENDPOINTS--------//
	mux.HandleFunc("PUT /process", handlers.HandlerIniciarProceso(variables.Instrucciones))
	mux.HandleFunc("GET /instrucciones", handlers.HandleInstructionRequest(variables.Instrucciones))
	mux.HandleFunc("GET /tabla-siguiente", handlers.HandleObtenerTabla)
	mux.HandleFunc("GET /acceso-tablas", handlers.HandlerAccesoTabla)
	mux.HandleFunc("GET /lectura", handlers.HandlerLecturaMemoria)
	mux.HandleFunc("GET /lecturaCompleta", handlers.HandlerLeerPaginaCompleta)
	mux.HandleFunc("POST /escritura", handlers.HandlerEscrituraMemoria)
	mux.HandleFunc("POST /escrituraCompleta", handlers.HandlerActualizarPagina)
	mux.HandleFunc("GET /resolverDireccionFisica", handlers.HandlerResolverDireccionFisica)
	mux.HandleFunc("GET /suspender", handlers.HandlerSuspenderProceso)
	mux.HandleFunc("POST /des-suspender", handlers.HandlerDesSuspenderProceso)
	mux.HandleFunc("POST /leerSwap", handlers.HandlerLeerSwap)
	mux.HandleFunc("POST /finalizarProceso", handlers.HandlerFinalizarProceso)
	mux.HandleFunc("POST /dump", handlers.HandleMemoryDump)
	//TODO: mux.HandleFunc("POST /dump", funciones.HandleDumpProccess)

	err = globals.IniciarServidor(variables.MemoryConfig.PortMemory, mux)
	if err != nil {
		log.Fatalf("Error al iniciar la Memoria: %v", err)
		return
	}
}
