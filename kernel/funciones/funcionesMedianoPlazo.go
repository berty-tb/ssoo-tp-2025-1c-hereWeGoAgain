package funciones

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

// cuando un proceso ingresa al estado BLOCKED se inicia un timer
// si el timer se termina y el proceso sigue en BLOCKED, se lo mueve a SUSP. BLOCKED
// se debe informar a memoria que el proceso se debe mandar a swap
// verificar si pueden ingresar procesos nuevos (de NEW o SUSP. READY)
// en la syscall de IO se inicia el timer
func IniciarTimerSuspension(pcb *structs.PCB) {
	tiempoSusp := variables.KernelConfig.SuspensionTime
	time.Sleep(time.Duration(tiempoSusp) * time.Millisecond)
	if procesoSigueEnBlocked(pcb) {
		ok := SolicitarSuspension(pcb.PID)
		if !ok {
			log.Printf("Error al solicitar suspensión del proceso %d a memoria", pcb.PID)
			return
		}
		SacarDeBlocked(pcb.PID)
		SetSuspBlocked(pcb)
		log.Printf("## (%d) Pasa del estado BLOCKED al estado SUSP. BLOCKED", pcb.PID)
		PlanificadorLargoPlazo() // Verifica si procesos en NEW o SUSP. READY pueden pasar a READY
	}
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
	url := fmt.Sprintf("http://%s:%d/suspender?pid=%d", variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory, pid)
	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		log.Printf("Error al solicitar suspensión a memoria: %v", err)
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func SacarDeBlocked(pid uint) {
	ColaBlocked.mu.Lock()
	defer ColaBlocked.mu.Unlock()
	for i, p := range ColaBlocked.Items {
		if p.PID == pid {
			ColaBlocked.Items = append(ColaBlocked.Items[:i], ColaBlocked.Items[i+1:]...)
			break
		}
	}
}
