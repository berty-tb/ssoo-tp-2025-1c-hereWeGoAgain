package funciones

import (
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

// cuando un proceso ingresa al estado BLOCKED se inicia un timer
// si el timer se termina y el proceso sigue en BLOCKED, se lo mueve a SUSP. BLOCKED
// se debe informar a memoria que el proceso se debe mandar a swap
// verificar si pueden ingresar procesos nuevos (de NEW o SUSP. READY)
func IniciarTimerSuspension(pcb *structs.PCB) {

	tiempoSusp := variables.KernelConfig.SuspensionTime
	time.Sleep(time.Duration(tiempoSusp) * time.Millisecond)
	// if procesoSigueEnBlocked(pcb) {
	// setSuspBlocked(pcb)
	// log.Printf("## (%d) Pasa del estado BLOCKED al estado SUSP. BLOCKED", pcb.PID)
	// SolicitarSuspension(pcb)
	// PlanificadorLargoPlazo()
}

// func procesoSigueEnBlocked
// func SolicitarSuspension
