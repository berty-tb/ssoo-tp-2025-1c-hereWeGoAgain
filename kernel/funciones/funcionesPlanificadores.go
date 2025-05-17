package funciones

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func AgregarAColaNew(proceso structs.Proceso) {
	if len(ColaNew.Items) == 0 {
		if !SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
			SetNew(proceso)
			SetReady(proceso.PCB)
			log.Printf("## (%d) Pasa del estado NEW al estado READY", proceso.PCB.PID)
		} else {
			// esperar a que finalice el proceso actual para inicializar mas
			Queue(proceso) // lo agrego para que espere en la cola de new, entra primero no importa el algoritmo porque la cola está vacía
			SetNew(proceso)
		}
	} else {
		InsertarPorAlgoritmoLP(proceso)
		SetNew(proceso)
	}
}

func InsertarPorAlgoritmoLP(proceso structs.Proceso) {
	switch variables.KernelConfig.ReadyIngressAlgorithm {
	case "FIFO":
		Queue(proceso)
	case "PMCP":
		InsertarOrdenadoPorTamanio(proceso)
	default:
		log.Fatalf("Algoritmo de planificación no válido: %s", variables.KernelConfig.SchedulerAlgorithm)
	}
}

func EnviarAExec() {
	if len(ColaReady.Items) == 0 {
		log.Println("No hay procesos en READY para ejecutar")
		return
	}

	procesoAEjecutar := InsertarPorAlgoritmoCP()
	if procesoAEjecutar == nil {
		return
	}

	SetExec(procesoAEjecutar)
	procesoAEjecutar.ME.TimesExec++
	log.Printf("## (%d) Pasa del estado READY al estado EXEC", procesoAEjecutar.PID)

	// Enviar el proceso CPU
	interfazProceso := globals.InterfazProceso{
		PID: procesoAEjecutar.PID,
		PC:  procesoAEjecutar.PC,
	}
	EnviarInterfazProceso(interfazProceso)
}

func InsertarPorAlgoritmoCP() *structs.PCB { // Devuelve un puntero al proceso a ejecutar
	switch variables.KernelConfig.SchedulerAlgorithm {
	case "FIFO":
		proceso, ok := Dequeue(ColaReady)
		if !ok {
			log.Println("Error al hacer el dequeue de READY")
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

func FinalizarProceso(pid uint) {
	log.Printf("Iniciando finalización del proceso con PID: %d", pid)

	// TODO: informar y esperar confirmación de Memoria
	var confirmacion bool = true // Simulo la confirmación con esto por ahora, habria que implementar el envio a memoria
	if !confirmacion {
		log.Fatalf("Error: Memoria no confirmó la finalización del proceso con PID: %d", pid)
		return
	}
	log.Println("Memoria confirmó la finalización del proceso.")

	// acá elimino el PCB de la lista de procesos activos
	// igual da lo mismo, los PID no se repiten nunca
	if _, exists := variables.PCBAsociados[pid]; exists {
		delete(variables.PCBAsociados, pid)
		delete(variables.ProcesoAsociados, pid)
		log.Printf("PCB del proceso con PID: %d liberado correctamente.", pid)
	} else {
		log.Fatalf("No se encontró el proceso con PID: %d, no pudo liberarse el PCB", pid)
	}

	if !IntentarInicializarDesdeColaSuspReady() {
		IntentarInicializarDesdeColaNew()
	}

	LoggearMetricasDeEstado(pid)

	log.Printf("Finalización del proceso con PID %d completada.", pid)
}

func IntentarInicializarDesdeColaNew() {
	for len(ColaNew.Items) > 0 {
		proceso, _ := DequeueNew()
		if !SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
			SetReady(proceso.PCB)
			log.Printf("## (%d) Pasa del estado NEW al estado READY", proceso.PCB.PID)
		} else {
			Queue(proceso) // Reinsertar en la cola si no hay espacio
			proceso.PCB.ME.TimesNew++
			log.Printf("## (%d) No hay espacio en memoria, se mantiene en NEW", proceso.PCB.PID)
			break
		}
	}
}

func IntentarInicializarDesdeColaSuspReady() bool {
	if len(ColaSuspReady.Items) > 0 {
		newProcess, _ := Dequeue(ColaSuspReady)
		//TODO: pedir a memoria que dessuspenda el proceso
		var confirmacion bool = true // Simulo la confirmación con esto por ahora, habria que implementar el envio a memoria
		if !confirmacion {
			log.Printf("Error: Memoria no confirmó la dessuspención del proceso con PID: %d", newProcess.PID)
			return false
		}
		SetReady(&newProcess)
		log.Printf("Proceso con PID %d movido de SUSP. READY a READY.", newProcess.PID)
		return true
	}
	return false
}

// PMCP
func InsertarOrdenadoPorTamanio(proceso structs.Proceso) {
	index := 0
	for index < len(ColaNew.Items) && ColaNew.Items[index].Size < proceso.Size {
		index++
	}
	ColaNew.Items = append(ColaNew.Items[:index], append([]structs.Proceso{proceso}, ColaNew.Items[index:]...)...)
}
