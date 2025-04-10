package main

import (
	"log"
	"net/http"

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

	mux := http.NewServeMux()

	// !! Comento EnviarMensaje() para probar
	// globals.EnviarMensaje(variables.IOConfig.IpKernel, variables.IOConfig.PortKernel, "Hola desde IO")

	// Se espera que se ingrese nombre para la Interfaz IO
	// Se conecta a Kernel -> le envía nombre, ip y puerto
	funciones.GenerarYEnviarInfoIO()

	// Servidor para que el Kernel se conecte y envíe peticiones de IO
	log.Println("IO iniciado para recibir peticiones", variables.IOConfig.PortIO)

	err := globals.IniciarServidor(variables.IOConfig.PortIO, mux)
	if err != nil {
		log.Fatalf("Error al iniciar servidor para peticiones: %v", err)
		return // o log.Fatal(err) o panic(err), según el caso
	}
	// Se esperan peticiones del Kernel
	// funciones.EsperarPeticiones()
	// en esta funcion se espera que el kernel indique el tiempo en milisegundos que
	// va a estar la IO en unsleep()

}
