package funciones

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func IniciarTimerSuspension(pcb *structs.PCB) {
	pid := pcb.PID
	tiempoSusp := variables.KernelConfig.SuspensionTime
	time.Sleep(time.Duration(tiempoSusp) * time.Millisecond)

	log.Printf("&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&")
	log.Printf("## (%d) Timer de suspensión finalizado", pid)
	log.Printf("&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&")

	if !procesoSigueEnBlocked(pcb) {
		log.Printf("## (%d) Ya no está en BLOCKED, no se suspende", pid)
		return
	}

	log.Printf("## (%d) Tiempo de bloqueo excedido. Solicitando suspensión...", pid)

	if !SolicitarSuspension(pid) {
		log.Printf("Error al solicitar suspensión del proceso %d a memoria", pid)
		return
	}

	SacarDeBlocked(pid)
	variables.PCBmutex.Lock()
	pcbActual := variables.PCBAsociados[pid]
	variables.PCBmutex.Unlock()

	if pcbActual == nil {
		log.Printf("PCB %d no encontrado al suspender", pid)
		return
	}

	variables.BloqueoPCB.Lock()
	SetSuspBlocked(pcbActual)
	defer variables.BloqueoPCB.Unlock()
	log.Printf("## (%d) Pasa del estado BLOCKED al estado SUSP. BLOCKED", pid)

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
		log.Printf("Error al solicitar suspensión a memoria: %v", err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Memoria respondió con estado %d al suspender PID %d", resp.StatusCode, pid)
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
