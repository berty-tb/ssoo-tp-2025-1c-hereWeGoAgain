package main

import (
	"fmt"

	"github.com/sisoputnfrba/tp-golang/io/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func main() {
	// Iniciar configuración
	globals.IniciarConfig("config/ioConfig.json", &variables.IOConfig)

	// Imprimir configuración
	fmt.Printf("Memoria Config: %v, %v, %v, %v,\n",
		variables.IOConfig.IpKernel,
		variables.IOConfig.PortKernel,
		variables.IOConfig.PortIO,
		variables.IOConfig.LogLevel,
	)
}
