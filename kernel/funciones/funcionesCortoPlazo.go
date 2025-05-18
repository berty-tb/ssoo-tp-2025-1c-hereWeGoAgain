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
	if procesoAEjecutar == nil { // TODO: manejar el error
		return
	}

	SetExec(procesoAEjecutar)
	log.Printf("## (%d) Pasa del estado READY al estado EXEC", procesoAEjecutar.PID)

	// Enviar el proceso CPU
	interfazProceso := globals.InterfazProceso{
		PID: procesoAEjecutar.PID,
		PC:  procesoAEjecutar.PC,
	}
	EnviarInterfazProceso(interfazProceso)

	// esperar la respuesta del cpu (esto bloquea hasta que llega algo por el canal)
	respuesta := <-globals.CanalRespuestaCPU

	ProcesarMotivoDevolucion(respuesta)
}

func ProcesarMotivoDevolucion(respuesta globals.RespuestaCPU) {
	switch respuesta.Motivo {
	//estos son ejemplos, no es la funcionalidad final
	//pero la idea es representar qué pasa cuando el motivo implica replanificar
	case "EXIT":
		delete(ProcesosEnEjecucion, respuesta.PID)
		FinalizarProceso(respuesta.PID) //esto igual se tendría que manejar con la syscall y acá hacer algún arreglo para que replanifique cuando eso esté hecho
		EnviarAExec()
	case "BLOCKED":
		delete(ProcesosEnEjecucion, respuesta.PID)
		SetBlocked(variables.PCBAsociados[respuesta.PID])
		EnviarAExec()
	case "PROXIMA_INSTRUCCION":
		interfazProceso := globals.InterfazProceso{
			PID: respuesta.PID,
			PC:  respuesta.PC + 1, //TODO:el cpu lo incrementa por si mismo cuando devuelve? como manejaria el goto?
		}
		EnviarInterfazProceso(interfazProceso)
	default:
		log.Printf("Motivo desconocido de la CPU: %s", respuesta.Motivo)
	}
}

func ObtenerPorAlgoritmoCP() *structs.PCB { // Devuelve un puntero al proceso a ejecutar
	switch variables.KernelConfig.SchedulerAlgorithm {
	case "FIFO":
		proceso, _ := Dequeue(ColaReady) // Sólo entra acá si hay procesos en READY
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
