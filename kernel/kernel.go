package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	//===============Arrancamos el logger================//
	logs.ConfigurarLogger("kernel.log")

	//===============Verificamos que el módulo pueda iniciarse================//
	funciones.VerificarEIniciar()

	var archivoPseudocodigo string = os.Args[1]
	tamanioProcesoTemp, err := strconv.ParseUint(os.Args[2], 10, 32) //base 10, 32 bits
	if err != nil {
		log.Fatalf("Error: El tamaño del proceso debe ser un número entero válido. %v", err)
	}
	tamanioProceso := uint(tamanioProcesoTemp)
	fmt.Printf("El archivo de pseudocódigo es: %s\n", archivoPseudocodigo)
	fmt.Printf("El tamaño del proceso es: %d\n", tamanioProceso)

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
	funciones.PlanificarProceso(archivoPseudocodigo, tamanioProceso, variables.KernelConfig.SchedulerAlgorithm)

	//===============Envío de mensajes y peticiones================//
	//globals.EnviarMensaje(variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory, "Hola desde Kernel")

	//===============Rutas del Kernel================//
	mux := http.NewServeMux()

	//===============Endpoints================//
	mux.HandleFunc("/message", globals.RecibirMensaje)
	mux.HandleFunc("POST /conectarInterfazCPU", funciones.RecibirInterfazCPU)

	//===============Iniciar servidor================//
	log.Println("Kernel iniciado en el puerto", variables.KernelConfig.PortKernel)

	// Ejemplo de envío de procesos a la CPU
	/*var interfaz globals.InterfazProceso
	for i := 1; i <= 5; i++ {
		interfaz.PID = i
		interfaz.PC = 1000 * i
		funciones.EnviarInterfazProceso(interfaz)
	} */

	err = globals.IniciarServidor(variables.KernelConfig.PortKernel, mux)
	if err != nil {
		log.Fatalf("Error al iniciar el Kernel: %v", err)
	}
}
