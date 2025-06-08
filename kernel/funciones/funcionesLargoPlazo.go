package funciones

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func PlanificadorLargoPlazo() {
	for ColaSuspReady.Len() > 0 {
		if !IntentarInicializarDesdeColaSuspReady() {
			return
		}
	}
	for ColaNew.Len() > 0 {
		if !IntentarInicializarDesdeColaNew() {
			return
		}
	}
}

func AgregarAColaNew(proceso structs.Proceso) {
	if len(ColaNew.Items) == 0 && len(ColaSuspReady.Items) == 0 {
		if SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
			SetNew(proceso)
			log.Printf("## (%d) Pasa del estado NEW al estado READY: ", proceso.PCB.PID)
			SetReady(proceso.PCB)
			return
		}
		ObtenerPorAlgoritmoLP(&proceso)
		SetNew(proceso)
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
	if _, exists := variables.PCBAsociados[pid]; exists {
		delete(variables.PCBAsociados, pid)
		delete(variables.ProcesoAsociados, pid)
		log.Printf("PCB del proceso con PID: %d liberado correctamente.", pid)
	} else {
		log.Printf("[WARNING] No se encontró el PCB para el PID: %d, probablemente ya estaba liberado.", pid)
	}

	log.Printf("Finalización del proceso con PID %d completada.", pid)

	PlanificadorLargoPlazo()
}

func IntentarInicializarDesdeColaNew() bool {
	for len(ColaNew.Items) > 0 {
		proceso, ok := ColaNew.Dequeue()
		if !ok {
			break
		}
		if SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
			SetReady(proceso.PCB)
			log.Printf("## (%d) Pasa del estado NEW al estado READY", proceso.PCB.PID)
			return true
		} else {
			ColaNew.Enqueue(proceso)
			proceso.PCB.ME.TimesNew++
			log.Printf("## (%d) No hay espacio en memoria, se mantiene en NEW", proceso.PCB.PID)
			break
		}
	}
	return false
}

func IntentarInicializarDesdeColaSuspReady() bool {
	if ColaSuspReady.Len() > 0 {
		proceso, ok := ColaSuspReady.Dequeue()
		if !ok {
			return false
		}
		//TODO: pedir a memoria que dessuspenda el proceso
		var confirmacion bool = true
		if !confirmacion {
			log.Printf("Error: Memoria no confirmó la dessuspención del proceso con PID: %d", proceso.PID)
			return false
		}
		SetReady(proceso)
		log.Printf("Proceso con PID %d movido de SUSP. READY a READY.", proceso.PID)
		return true
	}
	return false
}

func InsertarOrdenadoPorTamanio(cola *ProcesoQueue, proceso *structs.Proceso) {
	cola.Mu.Lock()
	defer cola.Mu.Unlock()
	idx := 0
	for idx < len(cola.Items) && cola.Items[idx].Size <= proceso.Size {
		idx++
	}
	cola.Items = append(cola.Items, nil)
	copy(cola.Items[idx+1:], cola.Items[idx:])
	cola.Items[idx] = proceso
}

func ObtenerPorAlgoritmoLP(proceso *structs.Proceso) {
	switch variables.KernelConfig.ReadyIngressAlgorithm {
	case "FIFO":
		ColaNew.Enqueue(proceso)
	case "PMCP":
		InsertarOrdenadoPorTamanio(ColaNew, proceso)
	default:
		log.Fatalf("Algoritmo de ingreso a NEW no válido: %s", variables.KernelConfig.ReadyIngressAlgorithm)
	}
}
