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

	logs.ConfigurarLogger("io.log")

	// Iniciar configuración
	globals.IniciarConfig("config/ioConfig.json", &variables.IOConfig)

	//Toma el nombre de la interfaz pasado por argumento
	name := os.Args[1]
	nameOK := funciones.AsignarNombreInterfaz(name)

	// Construir la ruta del archivo de configuración
	rutaConfig := fmt.Sprintf("config/%s.json", nameOK)

	// Verificar si existe el dispositivo
	if !globals.ArchivoExiste(rutaConfig) {
		log.Fatalf("El archivo de configuración para la interfaz %s no existe en la ruta: %s", nameOK, rutaConfig)
	}

	// Cargar configuración
	globals.IniciarConfig(rutaConfig, &variables.IOConfig)
	log.Printf("IO '%s' Config: %v, %v, %v, %v, %v\n",
		nameOK,
		variables.IOConfig.IpKernel,
		variables.IOConfig.PortKernel,
		variables.IOConfig.IpIO,
		variables.IOConfig.PortIO,
		variables.IOConfig.LogLevel,
	)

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
