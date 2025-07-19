package funciones

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func PlanificadorLargoPlazo() {

	for ColaSuspReady.Len() > 0 {
		if !IntentarInicializarDesdeColaSuspReady() {
			break
		}
	}
	for {
		if ColaNew.Len() == 0 {
			slog.Debug("## Cola New vacía, esperando nuevos procesos...")
			break
		}
		if !IntentarInicializarDesdeColaNew() {
			break
		}
	}
}

func AgregarAColaNew(proceso structs.Proceso) {
	SetNew(proceso)
	InsertarPorAlgoritmoLP(&proceso, ColaNew)
	go PlanificadorLargoPlazo()
}

func FinalizarProceso(pid uint) {
	variables.PCBmutex.Lock()
	pcb, ok := variables.PCBAsociados[pid]
	variables.PCBmutex.Unlock()

	if !ok {
		return
	}

	ActualizarTiempoEstado(pcb)
	pcb.Mutex.Lock()
	pcb.ME.TimesExit++
	pcb.Mutex.Unlock()

	if !FinalizarEnMemoria(pid) {
		return
	}

	slog.Info(fmt.Sprintf("## (%d) - Finaliza el proceso", pid))

	EliminarDeTodasLasColas(pid)
	LoggearMetricasDeEstado(pid)

	variables.PCBmutex.Lock()
	_, exists := variables.PCBAsociados[pid]
	variables.PCBmutex.Unlock()

	if exists {
		variables.PCBmutex.Lock()
		delete(variables.PCBAsociados, pid)
		variables.PCBmutex.Unlock()
		variables.ProcAsociadosMutex.Lock()
		delete(variables.ProcesoAsociados, pid)
		variables.ProcAsociadosMutex.Unlock()
	}

	go PlanificadorLargoPlazo()
}

func IntentarInicializarDesdeColaNew() bool {
	if ColaNew.Len() == 0 {
		return false
	}
	proceso, ok := ColaNew.Dequeue()

	if !ok {
		return false
	}
	if SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
		SetReady(proceso.PCB)
		return true
	}
	ColaNew.Mu.Lock()
	ColaNew.Items = append([]*structs.Proceso{proceso}, ColaNew.Items...)
	ColaNew.Mu.Unlock()
	slog.Debug(fmt.Sprintf("Memoria no disponible para inicializar el proceso con PID: %d desde NEW", proceso.PCB.PID))
	return false
}

func IntentarInicializarDesdeColaSuspReady() bool {
	if ColaSuspReady.Len() > 0 {
		proceso, ok := ColaSuspReady.Dequeue()
		if !ok {
			return false
		}
		confirmacion := SolicitarDesSuspension(proceso.PCB.PID)
		if !confirmacion {
			slog.Debug(fmt.Sprintf("Error: Memoria no confirmó la dessuspención del proceso con PID: %d", proceso.PCB.PID))
			ColaSuspReady.Mu.Lock()
			ColaSuspReady.Items = append([]*structs.Proceso{proceso}, ColaSuspReady.Items...)
			ColaSuspReady.Mu.Unlock()
			return false
		}
		SetReady(proceso.PCB)
		return true
	}
	return false
}

func SolicitarDesSuspension(pid uint) bool {
	url := fmt.Sprintf("http://%s:%d/des-suspender?PID=%d", variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory, pid)
	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al solicitar desuspensión a memoria: %v", err))
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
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

func InsertarPorAlgoritmoLP(proceso *structs.Proceso, cola *ProcesoQueue) {
	switch variables.KernelConfig.ReadyIngressAlgorithm {
	case "FIFO":
		cola.Enqueue(proceso)
	case "PMCP":
		InsertarOrdenadoPorTamanio(cola, proceso)
	default:
		log.Fatalf("Algoritmo de ingreso a NEW no válido: %s", variables.KernelConfig.ReadyIngressAlgorithm)
	}
}
