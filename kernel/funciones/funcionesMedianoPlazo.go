package funciones

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func IniciarTimerSuspension(pcb *structs.PCB) {
	pid := pcb.PID
	tiempoSusp := variables.KernelConfig.SuspensionTime
	time.Sleep(time.Duration(tiempoSusp) * time.Millisecond)

	if !procesoSigueEnBlocked(pcb) {
		return
	}

	slog.Debug(fmt.Sprintf("## (%d) Tiempo de bloqueo excedido. Solicitando suspensión...", pid))

	if !SolicitarSuspension(pid) {
		slog.Error(fmt.Sprintf("Error al solicitar suspensión del proceso %d a memoria", pid))
		return
	}

	SacarDeBlocked(pid)
	variables.PCBmutex.Lock()
	pcbActual := variables.PCBAsociados[pid]
	variables.PCBmutex.Unlock()

	if pcbActual == nil {
		slog.Error(fmt.Sprintf("PCB %d no encontrado al suspender", pid))
		return
	}

	variables.BloqueoPCB.Lock()
	SetSuspBlocked(pcbActual)
	defer variables.BloqueoPCB.Unlock()

	PlanificadorLargoPlazo()
}

func procesoSigueEnBlocked(pcb *structs.PCB) bool {
	ColaBlocked.mu.Lock()
	defer ColaBlocked.mu.Unlock()
	for _, p := range ColaBlocked.Items {
		if p.PID == pcb.PID {
			return true
		}
	}

	return false
}

func SolicitarSuspension(pid uint) bool {
	url := fmt.Sprintf("http://%s:%d/suspender?PID=%d",
		variables.KernelConfig.IpMemory,
		variables.KernelConfig.PortMemory,
		pid,
	)

	resp, err := http.Get(url)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al solicitar suspensión a memoria: %v", err))
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Error(fmt.Sprintf("Memoria respondió con estado %d al suspender PID %d", resp.StatusCode, pid))
		return false
	}

	return true
}

func SacarDeBlocked(pid uint) {
	ColaBlocked.mu.Lock()
	for i, p := range ColaBlocked.Items {
		if p.PID == pid {
			ColaBlocked.Items = append(ColaBlocked.Items[:i], ColaBlocked.Items[i+1:]...)
			break
		}
	}
	ColaBlocked.mu.Unlock()
}
