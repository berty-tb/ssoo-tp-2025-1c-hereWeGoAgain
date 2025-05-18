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
	// TODO: esperar devolucion de interfaz + motivo y proseguir con la ejecucion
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
