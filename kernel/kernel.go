package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/handlers"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	logs.ConfigurarLogger("kernel.log")

	funciones.VerificarEIniciar()

	var pathProcesoInicial = os.Args[1]
	sizeProcesoInicialTemp, err := strconv.ParseUint(os.Args[2], 10, 32) //base 10, 32 bits
	if err != nil {
		log.Fatalf("Error: El tamaño del proceso debe ser un número entero válido. %v", err)
	}
	sizeProcesoInicial := uint(sizeProcesoInicialTemp)
	fmt.Printf("El archivo de pseudocódigo pasado por parámetro es: %s\n", pathProcesoInicial)
	fmt.Printf("El tamaño del proceso pasado por parámetro es: %d\n", sizeProcesoInicial)

	globals.IniciarConfig("config/kernelConfig.json", &variables.KernelConfig)

	log.Printf("Kernel Config: %v, %v, %v, %v, %v, %v, %v\n",
		variables.KernelConfig.IpMemory,
		variables.KernelConfig.PortMemory,
		variables.KernelConfig.PortKernel,
		variables.KernelConfig.PortCPU,
		variables.KernelConfig.LogLevel,
		variables.KernelConfig.SchedulerAlgorithm,
		variables.KernelConfig.SuspensionTime,
	)

	//	syscalls.InitProc(pathProcesoInicial, sizeProcesoInicial)

	//===============Rutas================//
	mux := http.NewServeMux()

	//===============ENDPOINTS================//
	mux.HandleFunc("POST /conectarInterfaz", handlers.HandleInfoIO)
	mux.HandleFunc("POST /finIO", handlers.HandleFinIO)
	mux.HandleFunc("POST /modificarPC", handlers.HandlerModificarPC)
	mux.HandleFunc("POST /conectarInterfazCPU", handlers.HandleInterfazCPU)
	mux.HandleFunc("POST /syscall/IO", handlers.HandlerIO)
	mux.HandleFunc("POST /syscall/INIT_PROC", handlers.HandlerinitProc)
	mux.HandleFunc("POST /syscall/DUMP_MEMORY", handlers.HandlerDumpMemory)
	mux.HandleFunc("POST /syscall/EXIT", handlers.HandlerExit)
	mux.HandleFunc("POST /", handlers.HandleDesconectarIO)
	mux.HandleFunc("POST /printPC", handlers.HandlePrintPC)

	log.Println("Kernel iniciado en el puerto", variables.KernelConfig.PortKernel)
	log.Println("Instancias de CPU: ", variables.InstanciasCPU)

	err = globals.IniciarServidor(variables.KernelConfig.PortKernel, mux)
	if err != nil {
		log.Fatalf("Error al iniciar el Kernel: %v", err)
	}
}
