package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	funciones.VerificarEIniciar()
	var id_cpu string = os.Args[1]

	logs.ConfigurarLogger(fmt.Sprintf("%s.log", id_cpu))

	// Iniciar configuración
	globals.IniciarConfig(fmt.Sprintf("config/%s.json", id_cpu), &variables.CPUConfig)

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

	// Conexión a Kernel
	funciones.ConectarKernel(id_cpu)

	/*======== PRUEBA DE ENVIAR SOLICITUD DE INSTRUCCION A MEMORIA ========*/
	/*
		instruccion := globals.InterfazProceso{
			PID: uint(1),
			PC:  uint(1),
		}

		// Envío de instrucciones a la CPU
		rta, err := funciones.EnviarSolicitudInstruccion(instruccion)
		if err != nil {
			log.Fatalf("Error al solicitar instrucción a memoria")
			return
		}

		log.Printf("Respuesta de memoria: %s", rta.Instruccion)
	*/ //saco la prueba para que no queden cosas hardcodeadas en el tag del check 1
	/*========================= FIN PRUEBA =========================*/

	// Endpoints
	mux.HandleFunc("POST /procesos", funciones.RecibirInstruccionDeKernel)

	// Inicio de servidor
	err := globals.IniciarServidor(variables.CPUConfig.PortCPU, mux)
	if err != nil {
		log.Fatalf("Error al iniciar servidor para peticiones: %v", err)
		return
	}
}
