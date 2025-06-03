package funciones

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func EnviarAExec() {
	if len(ColaReady.Items) == 0 {
		log.Println("No hay procesos en READY para ejecutar")
		return
	}

	procesoAEjecutar := ObtenerPorAlgoritmoCP()
	if procesoAEjecutar == nil {
		log.Println("No se pudo obtener un proceso para ejecutar")
		return
	}

	SetExec(procesoAEjecutar)
	log.Printf("## (%d) Pasa del estado READY al estado EXEC", procesoAEjecutar.PID)

	EnviarInterfazProceso(procesoAEjecutar.PID)
}

func ProcesarMotivoDevolucion(respuesta globals.RespuestaCPU) {
	switch respuesta.Motivo {
	//estos son ejemplos, no es la funcionalidad final
	//pero la idea es representar qué pasa cuando el motivo implica replanificar
	case "EXIT":
		//delete(ProcesosEnEjecucion, respuesta.PID)
		//SetExit(variables.PCBAsociados[respuesta.PID])
		log.Println("me hice caca")
		EnviarAExec()
	case "BLOCKED":
		delete(ProcesosEnEjecucion, respuesta.PID)
		SetBlocked(variables.PCBAsociados[respuesta.PID])
		EnviarAExec()
	case "PROXIMA_INSTRUCCION":
		EnviarInterfazProceso(respuesta.PID)
	default:
		log.Printf("Motivo desconocido de la CPU: %s", respuesta.Motivo)
	}
}

func ObtenerPorAlgoritmoCP() *structs.PCB { // Devuelve un puntero al proceso a ejecutar
	switch variables.KernelConfig.SchedulerAlgorithm {
	case "FIFO":
		proceso, hayProceso := Dequeue(&ColaReady)
		if !hayProceso {
			return nil
		}
		return &proceso

	case "SJF":
		// TODO: lógica algoritmo SJF
	case "SRT":
		// TODO: lógica algoritmo SRT
	default:
		log.Fatalf("Algoritmo de planificación no válido: %s", variables.KernelConfig.SchedulerAlgorithm)
	}
	return nil
}
