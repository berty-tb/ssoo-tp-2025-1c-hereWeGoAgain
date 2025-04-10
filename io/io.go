package main

import (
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

	globals.EnviarMensaje(variables.IOConfig.IpKernel, variables.IOConfig.PortKernel, "Hola desde IO")

	// Se espera que se ingrese nombre para la Interfaz IO
	// Hago la función acá y después la acomodo

	/* func IngresarNombreIO(){
		// Leer nombre
		// Conectarse a Kernel -> le envía nombre, ip y puerto
		// Queda esperando peticiones
	} */

}
