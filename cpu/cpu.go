package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/cpu/cicloInstruccion"
	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	funciones.VerificarEIniciar()
	var idCpu = os.Args[1]

	logs.ConfigurarLogger(fmt.Sprintf("%s.log", idCpu))

	// Iniciar configuración
	globals.IniciarConfig(fmt.Sprintf("config/%s.json", idCpu), &variables.CPUConfig)

	log.Printf("CPU Config: %v, %v, %v, %v, %v, %v, %v, %v, %v, %v, %v\n",
		variables.CPUConfig.PortCPU,
		variables.CPUConfig.IpMemory,
		variables.CPUConfig.PortMemory,
		variables.CPUConfig.PortKernel,
		variables.CPUConfig.LogLevel,
		variables.CPUConfig.CacheEntries,
		variables.CPUConfig.CacheReplacement,
		variables.CPUConfig.CacheDelay,
		variables.CPUConfig.LogLevel,
		variables.CPUConfig.TlbReplacement,
		variables.CPUConfig.TlbEntries,
	)

	mux := http.NewServeMux()

	funciones.ConectarKernel(idCpu)

	// Endpoints
	mux.HandleFunc("POST /procesos", cicloInstruccion.RecibirInstruccionDeKernel)
	//mux.HandleFunc("POST /interrupcion", funciones.RecibirInterrupcion)

	err := globals.IniciarServidor(variables.CPUConfig.PortCPU, mux)
	if err != nil {
		log.Fatalf("Error al iniciar servidor para peticiones: %v", err)
		return
	}
}
