package funciones

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func AgregarAColaNew(proceso structs.Proceso) {
	if len(ColaNew.Items) == 0 {
		if !SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
			SetNew(proceso)
			log.Printf("## (%d) Pasa del estado NEW al estado READY", proceso.PCB.PID)
			SetReady(proceso.PCB)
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

func FinalizarProceso(pid uint) {
	log.Printf("[Kernel] Iniciando finalización del proceso con PID: %d", pid)

	confirmacion := FinalizarEnMemoria(pid)
	if !confirmacion {
		log.Printf("[ERROR] Memoria no confirmó la finalización del proceso con PID: %d", pid)
		return
	}
	log.Println("[OK] Memoria confirmó la finalización del proceso.")
	LoggearMetricasDeEstado(pid)
	// Liberar estructuras administrativas
	if _, exists := variables.PCBAsociados[pid]; exists {
		delete(variables.PCBAsociados, pid)
		delete(variables.ProcesoAsociados, pid)
		log.Printf("PCB del proceso con PID: %d liberado correctamente.", pid)
	} else {
		log.Printf("[WARNING] No se encontró el PCB para el PID: %d, probablemente ya estaba liberado.", pid)
	}

	// Intentar inicializar otro proceso
	if !IntentarInicializarDesdeColaSuspReady() {
		IntentarInicializarDesdeColaNew()
	}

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
