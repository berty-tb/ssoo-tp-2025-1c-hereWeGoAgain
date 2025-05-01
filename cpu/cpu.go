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

	/*======== PRUEBA DE CICLO DE INSTRUCCIÓN ========*/
	// Esta prueba solo funciona para que la instrucción se ejecute en todas las CPUs a la vez
	/*instruccion := globals.InterfazProceso{
		PID: uint(1),
		PC:  uint(0),
	}

	// Envío de instrucciones a la CPU
	rta, error_fetch := funciones.Fetch(instruccion)
	if error_fetch != nil {
		log.Fatalf("Error al solicitar instrucción a memoria")
		return
	}
	log.Printf("Resultado del fetch: %s", rta.Instruccion)

	// Decodificación de la instrucción recibida después del fetch
	instruccion_decodificada, interfaz_proceso, error_decode := funciones.DecodificarInstruccion(rta)
	if error_decode != nil {
		log.Fatalf("Error al decodificar la instrucción recibida desde la memoria")
		return
	}
	log.Printf("Resultado del decode: Nombre: %s, Argumentos: %s, PID: %d, PC: %d", instruccion_decodificada.Codigo, instruccion_decodificada.Argumentos, interfaz_proceso.PID, interfaz_proceso.PC)

	// Ejecución de la instrucción de la instrucción decodificada
	error_execute := funciones.EjecutarInstruccion(instruccion_decodificada, interfaz_proceso)
	if error_execute != nil {
		log.Fatalf("Error al ejecutar la instrucción decodificada")
		return
	}
	log.Printf("Resultado de la ejecución: %s ejecutada correctamente", instruccion_decodificada.Codigo)
	*/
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
