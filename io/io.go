package main

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/io/funciones"
	"github.com/sisoputnfrba/tp-golang/io/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	logs.ConfigurarLogger("io.log")
	// Iniciar configuración
	globals.IniciarConfig("config/ioConfig.json", &variables.IOConfig)

	// Imprimir configuración
	log.Printf("IO Config: %v, %v, %v, %v,\n",
		variables.IOConfig.IpKernel,
		variables.IOConfig.PortKernel,
		variables.IOConfig.PortIO,
		variables.IOConfig.LogLevel,
	)

	// !! Comento EnviarMensaje() para probar
	// globals.EnviarMensaje(variables.IOConfig.IpKernel, variables.IOConfig.PortKernel, "Hola desde IO")

	// Se espera que se ingrese nombre para la Interfaz IO
	// Se conecta a Kernel -> le envía nombre, ip y puerto
	funciones.GenerarYEnviarInfoIO()

	// Se esperan peticiones del Kernel

}
