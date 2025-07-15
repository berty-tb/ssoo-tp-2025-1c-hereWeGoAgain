package funciones

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
	"log"
	"log/slog"
	"net/http"
)

func PlanificadorLargoPlazo() {
	for ColaSuspReady.Len() > 0 {
		if !IntentarInicializarDesdeColaSuspReady() {
			break
		}
	}
	for {
		if ColaNew.Len() == 0 {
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
	slog.Debug("quiero metricas mutex")
	variables.MetricasMutex.Lock()
	slog.Debug("tomo metricas mutex")
	pcb := variables.PCBAsociados[pid]
	ActualizarTiempoEstado(pcb)
	pcb.ME.TimesExit++
	variables.MetricasMutex.Unlock()
	slog.Debug("libero metricas mutex")

	if !FinalizarEnMemoria(pid) {
		return
	}

	slog.Info(fmt.Sprintf("## (%d) - Finaliza el proceso", pid))

	EliminarDeTodasLasColas(pid)

	LoggearMetricasDeEstado(pid)

	/*slog.Debug("quiero pcb mutex")
	variables.PCBmutex.Lock()
	slog.Debug("tomo pcb mutex")
	if _, exists := variables.PCBAsociados[pid]; exists {
		delete(variables.PCBAsociados, pid)
		slog.Debug("quiero el procAsociados mutex")
		variables.ProcAsociadosMutex.Lock()
		slog.Debug("tomo el procAsociados mutex")
		delete(variables.ProcesoAsociados, pid)
		variables.ProcAsociadosMutex.Unlock()
		slog.Debug("libero el procAsociados mutex")
	}
	variables.PCBmutex.Unlock()
	slog.Debug("libero pcb mutex")*/

	go PlanificadorLargoPlazo()
}

func IntentarInicializarDesdeColaNew() bool {
	if len(ColaNew.Items) == 0 {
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
	InsertarPorAlgoritmoLP(proceso, ColaNew)
	slog.Debug("quiero metricas mutex")
	variables.MetricasMutex.Lock()
	slog.Debug("tomo metricas mutex")
	proceso.PCB.ME.TimesNew++
	variables.MetricasMutex.Unlock()
	slog.Debug("libero metricas mutex")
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
			slog.Error(fmt.Sprintf("Error: Memoria no confirmó la dessuspención del proceso con PID: %d", proceso.PCB.PID))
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
