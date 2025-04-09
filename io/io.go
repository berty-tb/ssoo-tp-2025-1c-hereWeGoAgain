package main

import (
	"fmt"
	"log"

	"github.com/sisoputnfrba/tp-golang/io/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	logs.ConfigurarLogger("io.log")
	// Iniciar configuración
	globals.IniciarConfig("config/ioConfig.json", &variables.IOConfig)

	// Imprimir configuración
	log.Printf("Memoria Config: %v, %v, %v, %v,\n",
		variables.IOConfig.IpKernel,
		variables.IOConfig.PortKernel,
		variables.IOConfig.PortIO,
		variables.IOConfig.LogLevel,
	)

	fmt.Println(variables.IOConfig.IpKernel)
	fmt.Println(variables.IOConfig.PortKernel)
	globals.EnviarMensaje(variables.IOConfig.IpKernel, variables.IOConfig.PortKernel, "Hola desde IO")
}
