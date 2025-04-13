package main

import (
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	logs.ConfigurarLogger("cpu.log")

	// Iniciar configuración
	globals.IniciarConfig("config/cpuConfig.json", &variables.CPUConfig)

	log.Printf("Kernel Config: %v, %v, %v, %v, %v, %v, %v, %v, %v, %v, %v\n",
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

	globals.EnviarMensaje(variables.CPUConfig.IpMemory, variables.CPUConfig.PortMemory, "Hola desde CPU")
	globals.EnviarMensaje(variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel, "Hola desde CPU")

	mux := http.NewServeMux()

	// Conexión a Kernel
	funciones.ConectarKernel()

	instruccion := globals.InterfazProceso{
		PID: int(1),
		PC:  int(1),
	}

	// Envío de instrucciones a la CPU
	rta, err := funciones.EnviarSolicitudInstruccion(instruccion)
	if err != nil {
		log.Fatalf("Error al solicitar instrucción a memoria")
		return
	}

	log.Printf("Respuesta de memoria: %s", rta.Instruccion)

	// Endpoints
	mux.HandleFunc("POST /procesos", funciones.RecibirInstruccionDeKernel)

	// Inicio de servidor
	err = globals.IniciarServidor(variables.CPUConfig.PortCPU, mux)
	if err != nil {
		log.Fatalf("Error al iniciar servidor para peticiones: %v", err)
		return
	}
}
