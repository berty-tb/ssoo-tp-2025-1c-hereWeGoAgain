package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/handlerCPU"
	"github.com/sisoputnfrba/tp-golang/kernel/handlerIO"
	"github.com/sisoputnfrba/tp-golang/kernel/syscalls"
	"github.com/sisoputnfrba/tp-golang/kernel/handlers"
	"github.com/sisoputnfrba/tp-golang/kernel/syscalls"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	//===============Arrancamos el logger================//
	logs.ConfigurarLogger("kernel.log")

	//===============Verificamos y esperamos el inicio================//
	funciones.VerificarEIniciar()

	var pathProcesoInicial string = os.Args[1]
	sizeProcesoInicialTemp, err := strconv.ParseUint(os.Args[2], 10, 32) //base 10, 32 bits
	if err != nil {
		log.Fatalf("Error: El tamaño del proceso debe ser un número entero válido. %v", err)
	}
	sizeProcesoInicial := uint(sizeProcesoInicialTemp)
	fmt.Printf("El archivo de pseudocódigo es: %s\n", pathProcesoInicial)
	fmt.Printf("El tamaño del proceso es: %d\n", sizeProcesoInicial)

	//===============Iniciamos la configuración================//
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

	//===============Planifico el archivo pasado por parámetro================//
	syscalls.INIT_PROC(pathProcesoInicial, sizeProcesoInicial)

	//===============Envío de mensajes y peticiones================//
	//globals.EnviarMensaje(variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory, "Hola desde Kernel")

	//===============Rutas del Kernel================//
	mux := http.NewServeMux()

	//===============ENDPOINTS del Kernel================//

	mux.HandleFunc("POST /conectarInterfaz", handlerIO.RecibirInfoIO)
	mux.HandleFunc("POST /finIO", handlerIO.HandleFinIO)
	mux.HandleFunc("/message", globals.RecibirMensaje)
	mux.HandleFunc("POST /modificarPC", handlers.HandlerModificarPC)
	mux.HandleFunc("POST /conectarInterfazCPU", funciones.RecibirInterfazCPU)
	mux.HandleFunc("POST /syscall/IO", syscalls.HandlerIO)
	mux.HandleFunc("POST /syscall/INIT_PROC", syscalls.HandlerINIT_PROC)
	mux.HandleFunc("POST /conectarInterfazCPU", handlerCPU.RecibirInterfazCPU)

	//===============Iniciar servidor================//
	log.Println("Kernel iniciado en el puerto", variables.KernelConfig.PortKernel)
	log.Println("Instancias de CPU: ", variables.InstanciasCPU)

	err = globals.IniciarServidor(variables.KernelConfig.PortKernel, mux)
	if err != nil {
		log.Fatalf("Error al iniciar el Kernel: %v", err)
	}
}
