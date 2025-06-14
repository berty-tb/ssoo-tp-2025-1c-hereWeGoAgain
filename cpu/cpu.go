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
	variables.IdCpu = os.Args[1]

	logs.ConfigurarLogger(fmt.Sprintf("%s.log", variables.IdCpu))

	// Iniciar configuración
	globals.IniciarConfig(fmt.Sprintf("config/%s.json", variables.IdCpu), &variables.CPUConfig)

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

	// Inicializo la TLB
	funciones.InitTLB()

	// Inicializo la Cache
	funciones.InitCache()

	mux := http.NewServeMux()

	funciones.ConectarKernel(variables.IdCpu)

	// Endpoints
	mux.HandleFunc("POST /procesos", cicloInstruccion.RecibirInstruccionDeKernel)
	mux.HandleFunc("POST /interrupcion", funciones.RecibirInterrupcion)

	err := globals.IniciarServidor(variables.CPUConfig.PortCPU, mux)
	if err != nil {
		log.Fatalf("Error al iniciar servidor para peticiones: %v", err)
		return
	}
}
