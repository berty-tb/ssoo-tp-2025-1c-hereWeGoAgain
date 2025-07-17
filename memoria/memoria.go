package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/memoria/funciones"

	"github.com/sisoputnfrba/tp-golang/memoria/handlers"

	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	globals.IniciarConfig("config/memoriaConfig.json", &variables.MemoryConfig)
	logs.ConfigurarLogger("memoria.log", variables.MemoryConfig.LogLevel)

	mux := http.NewServeMux()
	slog.Info(fmt.Sprintf("Memoria iniciada en el puerto: %d", variables.MemoryConfig.PortMemory))

	variables.UserMemory = &globals.UserMemory{
		Memory: make([]byte, variables.MemoryConfig.MemorySize),
	}

	variables.BitMap = make([]bool, variables.MemoryConfig.MemorySize/variables.MemoryConfig.PageSize)

	err := funciones.InitSwap()
	if err != nil {
		slog.Error(fmt.Sprintf("error initswap"))
		return
	}

	//--------ENDPOINTS--------//
	mux.HandleFunc("PUT /process", handlers.HandlerIniciarProceso(variables.Instrucciones))
	mux.HandleFunc("GET /suspender", handlers.HandlerSuspenderProceso)
	mux.HandleFunc("POST /des-suspender", handlers.HandlerDesSuspenderProceso)
	mux.HandleFunc("POST /finalizarProceso", handlers.HandlerFinalizarProceso)
	mux.HandleFunc("GET /lectura", handlers.HandlerLecturaMemoria)
	mux.HandleFunc("POST /escritura", handlers.HandlerEscrituraMemoria)
	mux.HandleFunc("GET /lecturaCompleta", handlers.HandlerLeerPaginaCompleta)
	mux.HandleFunc("POST /escrituraCompleta", handlers.HandlerActualizarPagina)
	mux.HandleFunc("POST /dump", handlers.HandleMemoryDump)
	mux.HandleFunc("GET /tamanoPagina", handlers.HandlerTamanoPagina)
	mux.HandleFunc("GET /instrucciones", handlers.HandleInstructionRequest(variables.Instrucciones))
	mux.HandleFunc("GET /marco", handlers.HandlerObtenerMarco)
	mux.HandleFunc("POST /leerSwap", handlers.HandlerLeerSwap)

	err = globals.IniciarServidor(variables.MemoryConfig.PortMemory, mux)
	if err != nil {
		log.Fatalf("Error al iniciar la Memoria: %v", err)
		return
	}
}
