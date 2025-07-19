package funciones

import (
	"fmt"
	"log/slog"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func EnviarAExec() {
	cpusLibres := ObtenerCPUsLibres()

	if len(cpusLibres) == 0 {
		slog.Debug("No hay CPUs libres para ejecutar procesos")
		return
	}

	ColaReady.mu.Lock()
	colaReadyLen := len(ColaReady.Items)
	ColaReady.mu.Unlock()

	slog.Debug(fmt.Sprintf("Cola de Ready tiene %d procesos", colaReadyLen))

	if colaReadyLen == 0 {
		slog.Debug("No hay nada en ready")
		return
	}

	for _, cpuID := range cpusLibres {
		procesoAEjecutar := ObtenerPorAlgoritmoCP()
		if procesoAEjecutar == nil {
			return
		}

		SetExecEnCPU(cpuID, procesoAEjecutar)
	}
}

func ProcesarMotivoDevolucion(respuesta globals.RespuestaCPU) {

	variables.PCBmutex.Lock()
	pcb, ok := variables.PCBAsociados[respuesta.PID]
	variables.PCBmutex.Unlock()

	if !ok || pcb == nil {
		if respuesta.Motivo == "EXIT" {
			EnviarInterrupcion(respuesta.CpuId)
			variables.ProcEjecMutex.Lock()
			delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
			variables.ProcEjecMutex.Unlock()
			EnviarAExec()
			return
		}
		return
	}

	switch respuesta.Motivo {
	case "BLOCKED":
		pcb.Mutex.Lock()
		pcb.PC = respuesta.PC
		pcb.Mutex.Unlock()
		if variables.KernelConfig.SchedulerAlgorithm == "SRT" || variables.KernelConfig.SchedulerAlgorithm == "SJF" {
			ActualizarEstimacionRafaga(pcb, respuesta.RafagaReal)
		}

		variables.ProcEjecMutex.Lock()
		delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
		variables.ProcEjecMutex.Unlock()
		EnviarAExec()
	case "PROXIMA_INSTRUCCION":
		pcb.Mutex.Lock()
		pcb.PC = respuesta.PC
		pcb.RafagaEjecutadaActual = respuesta.RafagaReal
		pcb.Mutex.Unlock()
	case "INTERRUPCION":
		variables.SRTMutex.Lock()
		proximo, ok := variables.SRTPendientes[respuesta.CpuId]
		variables.SRTMutex.Unlock()
		variables.ProcEjecMutex.Lock()
		delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
		variables.ProcEjecMutex.Unlock()
		if ok {
			variables.SRTMutex.Lock()
			delete(variables.SRTPendientes, respuesta.CpuId)
			variables.SRTMutex.Unlock()
			SetExecEnCPU(respuesta.CpuId, proximo)
			slog.Info(fmt.Sprintf("## (%d) Pasa del estado EXEC al estado READY", pcb.PID))
			SetReady(pcb)
		}
	default:
		slog.Debug(fmt.Sprintf("Motivo desconocido de la CPU: %s", respuesta.Motivo))
	}
}

func ObtenerCPUsLibres() []string {
	var libres []string

	variables.CPUPoolMutex.Lock()
	cpuIDs := make([]string, 0, len(variables.InstanciasCPU))
	for cpuID := range variables.InstanciasCPU {
		cpuIDs = append(cpuIDs, cpuID)
	}
	variables.CPUPoolMutex.Unlock()

	for _, cpuID := range cpuIDs {
		variables.ProcEjecMutex.Lock()
		if variables.ProcesosEnEjecucion[cpuID] == nil {
			libres = append(libres, cpuID)
		}
		variables.ProcEjecMutex.Unlock()
	}

	return libres
}

func SetExecEnCPU(cpuID string, pcb *structs.PCB) {
	if pcb == nil {
		slog.Debug("sfjdsdlksjlfksdjfsjkdfsldkjfsjkdlsjkfsjlkfljskdfjlksdflksdfsdfjsdfjlksdfjksfjksdfjlsdfljsdfkjlsdfjksdjfsdjfsdlkfsdjfksdjkfsdjklfsdjfksdjkfsdjfsjdkfsjdkfsjdfsjdflksdf\n\n\n\n")
		return
	}
	variables.ProcEjecMutex.Lock()
	variables.ProcesosEnEjecucion[cpuID] = pcb
	variables.ProcEjecMutex.Unlock()
	if pcb == nil {
		return
	}
	ActualizarTiempoEstado(pcb)
	if pcb == nil {
		return
	}

	pcb.Mutex.Lock()
	pcb.EstadoActual = structs.EXEC
	pcb.ME.TimesExec++
	pcb.RafagaEjecutadaActual = 0
	slog.Info(fmt.Sprintf("## (%d) Pasa del estado READY al estado EXEC", pcb.PID))
	pcb.Mutex.Unlock()
	EnviarInterfazProceso(cpuID, pcb.PID)
}

func ObtenerPorAlgoritmoCP() *structs.PCB {
	switch variables.KernelConfig.SchedulerAlgorithm {
	case "FIFO":
		proceso, hayProceso := ColaReady.Dequeue()
		if !hayProceso {
			return nil
		}
		return proceso
	case "SJF", "SRT":
		proceso, ok := DequeueSJF(ColaReady)
		if !ok {
			return nil
		}
		return proceso
	default:
		slog.Error(fmt.Sprintf("Algoritmo de planificación no válido: %s", variables.KernelConfig.SchedulerAlgorithm))
	}
	return nil
}

func ActualizarEstimacionRafaga(pcb *structs.PCB, rafagaReal float64) {
	alpha := variables.KernelConfig.Alpha
	pcb.Mutex.Lock()
	pcb.EstimacionRafaga = float64(alpha)*rafagaReal + (1-float64(alpha))*pcb.EstimacionRafaga
	pcb.Mutex.Unlock()
}

func DesalojoSRT(pcbNuevo *structs.PCB) {
	var maxEstimacion float64 = -1
	var cpuADesalojar string
	var pcbADesalojar *structs.PCB

	variables.ProcEjecMutex.Lock()
	for cpuID, pcb := range variables.ProcesosEnEjecucion {
		pcb.Mutex.Lock()
		if (pcb.EstimacionRafaga - pcb.RafagaEjecutadaActual) > maxEstimacion {
			maxEstimacion = pcb.EstimacionRafaga - pcb.RafagaEjecutadaActual
			cpuADesalojar = cpuID
			pcbADesalojar = pcb
		}
		pcb.Mutex.Unlock()
	}
	variables.ProcEjecMutex.Unlock()

	if (pcbNuevo.EstimacionRafaga) < maxEstimacion && pcbADesalojar != nil {
		slog.Info(fmt.Sprintf("## (%d) - Desalojado por algoritmo SJF/SRT", pcbADesalojar.PID))
		SacarDeColaPorPID(ColaReady, pcbNuevo.PID)
		variables.SRTMutex.Lock()
		variables.SRTPendientes[cpuADesalojar] = pcbNuevo
		variables.SRTMutex.Unlock()
		EnviarInterrupcion(cpuADesalojar)
	}
}
