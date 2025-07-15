package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/io/funciones"
	"github.com/sisoputnfrba/tp-golang/io/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {

	globals.IniciarConfig("config/ioConfig.json", &variables.IOConfig)
	logs.ConfigurarLogger("io.log", variables.IOConfig.LogLevel)

	name := os.Args[1]
	nameOK := funciones.AsignarNombreInterfaz(name)

	rutaConfig := fmt.Sprintf("config/%s.json", nameOK)

	if !globals.ArchivoExiste(rutaConfig) {
		log.Fatalf("El archivo de configuración para la interfaz %s no existe en la ruta: %s", nameOK, rutaConfig)
	}

	globals.IniciarConfig(rutaConfig, &variables.IOConfig)

	mux := http.NewServeMux()

	funciones.ConectarKernel()

	funciones.ManejarSenialFin()

	mux.HandleFunc("POST /peticionIO", funciones.HandleKernelRequests)

	err := globals.IniciarServidor(variables.IOConfig.PortIO, mux)
	if err != nil {
		log.Fatalf("Error al iniciar servidor para peticiones: %v", err)
		return
	}
}
