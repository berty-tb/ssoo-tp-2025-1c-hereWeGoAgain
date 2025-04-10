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
	// Arrancamos el logger
	logs.ConfigurarLogger("kernel.log")

	// Verificamos que el módulo efectivamente pueda iniciarse
	funciones.VerificarEIniciar()

	// Iniciamos la configuración
	globals.IniciarConfig("config/kernelConfig.json", &variables.KernelConfig)

	log.Printf("Kernel Config: %v, %v, %v, %v, %v, %v\n",
		variables.KernelConfig.IpMemory,
		variables.KernelConfig.PortMemory,
		variables.KernelConfig.PortKernel,
		variables.KernelConfig.LogLevel,
		variables.KernelConfig.SchedulerAlgorithm,
		variables.KernelConfig.SuspensionTime,
	)

	//===============Rutas del Kernel================//
	mux := http.NewServeMux()

	//===============Endpoints================//
	mux.HandleFunc("/message", globals.RecibirMensaje)

	//===============Iniciar servidor================//
	log.Println("Kernel iniciado en el puerto", variables.KernelConfig.PortKernel)

	globals.EnviarMensaje(variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory, "Hola desde Kernel")

	err := globals.IniciarServidor(variables.KernelConfig.PortKernel, mux)
	if err != nil {
		log.Fatalf("Error al iniciar el Kernel: %v", err)
		return
	}
}
