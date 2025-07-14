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
	slog.Debug("quiero pcb mutex")
	variables.PCBmutex.Lock()
	slog.Debug("tomo pcb mutex")
	pcbActual := variables.PCBAsociados[pid]
	variables.PCBmutex.Unlock()
	slog.Debug("libero pcb mutex")

	if pcbActual == nil {
		slog.Error(fmt.Sprintf("PCB %d no encontrado al suspender", pid))
		return
	}

	slog.Debug("quiero bloqueoPCB mutex")
	variables.BloqueoPCB.Lock()
	slog.Debug("tomo bloqueoPCB mutex")
	SetSuspBlocked(pcbActual)
	defer variables.BloqueoPCB.Unlock()
	slog.Debug("libero bloqueoPCB mutex")

	PlanificadorLargoPlazo()
}

func procesoSigueEnBlocked(pcb *structs.PCB) bool {
	slog.Debug("quiero cola blocked mutex")
	ColaBlocked.mu.Lock()
	slog.Debug("tomo cola blocked mutex")
	defer slog.Debug("libero cola blocked mutex")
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
	slog.Debug("quiero cola blocked mutex")
	ColaBlocked.mu.Lock()
	slog.Debug("tomo cola blocked mutex")
	for i, p := range ColaBlocked.Items {
		if p.PID == pid {
			ColaBlocked.Items = append(ColaBlocked.Items[:i], ColaBlocked.Items[i+1:]...)
			break
		}
	}
	ColaBlocked.mu.Unlock()
	slog.Debug("libero cola blocked mutex")
}
