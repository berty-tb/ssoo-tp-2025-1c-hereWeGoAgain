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

	//---------ENDPOINTS---------//
	mux.HandleFunc("POST /peticionIO", funciones.HandleKernelRequests)

	err := globals.IniciarServidor(variables.IOConfig.PortIO, mux)
	if err != nil {
		log.Fatalf("Error al iniciar servidor para peticiones: %v", err)
		return
	}
}
