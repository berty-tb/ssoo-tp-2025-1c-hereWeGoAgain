package main

import (
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/memoria/funciones"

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

	log.Printf("Bitmap inicializado con %d marcos libres", len(variables.BitMap))

	err := funciones.InitSwap()
	if err != nil {
		log.Printf("error initswap")
		return
	}

	//--------ENDPOINTS--------//
	mux.HandleFunc("PUT /process", handlers.HandlerIniciarProceso(variables.Instrucciones))
	mux.HandleFunc("GET /suspender", handlers.HandlerSuspenderProceso)
	mux.HandleFunc("POST /des-suspender", handlers.HandlerDesSuspenderProceso)
	mux.HandleFunc("POST /finalizarProceso", handlers.HandlerFinalizarProceso)
	mux.HandleFunc("GET /acceso-tablas", handlers.HandlerAccesoTabla)
	mux.HandleFunc("GET /lectura", handlers.HandlerLecturaMemoria)
	mux.HandleFunc("POST /escritura", handlers.HandlerEscrituraMemoria)
	mux.HandleFunc("GET /lecturaCompleta", handlers.HandlerLeerPaginaCompleta)
	mux.HandleFunc("POST /escrituraCompleta", handlers.HandlerActualizarPagina)
	mux.HandleFunc("POST /dump", handlers.HandleMemoryDump)

	mux.HandleFunc("GET /instrucciones", handlers.HandleInstructionRequest(variables.Instrucciones))
	mux.HandleFunc("GET /resolverDireccionFisica", handlers.HandlerResolverDireccionFisica)
	mux.HandleFunc("POST /leerSwap", handlers.HandlerLeerSwap)

	mux.HandleFunc("GET /tabla-siguiente", handlers.HandleObtenerTabla)

	err = globals.IniciarServidor(variables.MemoryConfig.PortMemory, mux)
	if err != nil {
		log.Fatalf("Error al iniciar la Memoria: %v", err)
		return
	}
}
