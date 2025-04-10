package main

import (
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/io/funciones"
	"github.com/sisoputnfrba/tp-golang/io/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {

	logs.ConfigurarLogger("io.log")
	// Iniciar configuración
	globals.IniciarConfig("config/ioConfig.json", &variables.IOConfig)

	//Toma el nombre de la interfaz pasado por argumento
	name := os.Args[1]
	nameOK := funciones.AsignarNombreInterfaz(name)

	mux := http.NewServeMux()

	funciones.ConectarKernel(nameOK)

	// Servidor para que el Kernel se conecte y envíe peticiones de IO
	log.Println("IO iniciado para recibir peticiones", variables.IOConfig.PortIO)

	err := globals.IniciarServidor(variables.IOConfig.PortIO, mux)
	if err != nil {
		log.Fatalf("Error al iniciar servidor para peticiones: %v", err)
		return // o log.Fatal(err) o panic(err), según el caso
	}
}
