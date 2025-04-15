package main

import (
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	logs.ConfigurarLogger("kernel.log")
	// Iniciar configuración
	globals.IniciarConfig("config/kernelConfig.json", &variables.KernelConfig)

	log.Printf("Kernel Config: %v, %v, %v, %v, %v, %v\n",
		variables.KernelConfig.IpMemory,
		variables.KernelConfig.PortMemory,
		variables.KernelConfig.PortKernel,
		variables.KernelConfig.LogLevel,
		variables.KernelConfig.SchedulerAlgorithm,
		variables.KernelConfig.SuspensionTime,
	)

	mux := http.NewServeMux()

	//===============ENDPOINTS del Kernel================//
	//Recibir mensajes
	mux.HandleFunc("/message", globals.RecibirMensaje)
	mux.HandleFunc("POST /conectarInterfaz", funciones.RecibirInfoIO)
	mux.HandleFunc("POST /finIO", funciones.HandleFinIO)

	//iniciar servidor
	log.Println("Kernel iniciado en el puerto", variables.KernelConfig.PortKernel)

	// !! Comento EnviarMensaje() para probar
	//globals.EnviarMensaje(variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory, "Hola desde Kernel")

	err := globals.IniciarServidor(variables.KernelConfig.PortKernel, mux)
	if err != nil {
		log.Fatalf("Error al iniciar el Kernel: %v", err)
		return // o log.Fatal(err) o panic(err), según el caso
	}
}
