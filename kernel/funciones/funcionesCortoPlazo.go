package funciones

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
	"log/slog"
)

func EnviarAExec() {
	cpusLibres := ObtenerCPUsLibres()

	if len(cpusLibres) == 0 {
		slog.Info("No hay CPUs libres para ejecutar procesos")
		return
	}

	if ColaReady.Len() == 0 {
		slog.Info("No hay nada en ready")
		return
	}

	slog.Info("DASDASDA")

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
		return
	}

	switch respuesta.Motivo {
	case "EXIT":
		EnviarInterrupcion(respuesta.CpuId)
		variables.ProcEjecMutex.Lock()
		delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
		variables.ProcEjecMutex.Unlock()
		EnviarAExec()
	case "BLOCKED":
		EnviarInterrupcion(respuesta.CpuId)
		variables.PCBmutex.Lock()
		pcb.PC = respuesta.PC
		variables.PCBmutex.Unlock()
		if variables.KernelConfig.SchedulerAlgorithm == "SRT" || variables.KernelConfig.SchedulerAlgorithm == "SJF" {
			ActualizarEstimacionRafaga(pcb, respuesta.RafagaReal)
			slog.Info("%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%")
			slog.Info(fmt.Sprintf("## (%d) - Actualiza estimación de ráfaga a %f", pcb.PID, pcb.EstimacionRafaga))
			slog.Info("%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%")
		}
		variables.ProcEjecMutex.Lock()
		delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
		variables.ProcEjecMutex.Unlock()
		EnviarAExec()
	case "PROXIMA_INSTRUCCION":
		variables.PCBmutex.Lock()
		defer variables.PCBmutex.Unlock()
		pcb.PC = respuesta.PC
		pcb.RafagaEjecutadaActual = respuesta.RafagaReal
	case "INTERRUPCION":
		variables.SRTMutex.Lock()
		proximo, ok := variables.SRTPendientes[respuesta.CpuId]
		variables.SRTMutex.Unlock()
		if ok {
			variables.SRTMutex.Lock()
			delete(variables.SRTPendientes, respuesta.CpuId)
			variables.SRTMutex.Unlock()
			SetExecEnCPU(respuesta.CpuId, proximo)
			variables.PCBmutex.Lock()
			pcbDesalojado := variables.PCBAsociados[respuesta.PID]
			variables.PCBmutex.Unlock()
			slog.Info(fmt.Sprintf("## (%d) Pasa del estado EXEC al estado READY", pcbDesalojado.PID))
			SetReady(pcbDesalojado)
		}
	default:
		slog.Debug(fmt.Sprintf("Motivo desconocido de la CPU: %s", respuesta.Motivo))
	}
}

func ObtenerCPUsLibres() []string {
	var libres []string
	variables.CPUPoolMutex.Lock()
	for cpuID := range variables.InstanciasCPU {
		variables.ProcEjecMutex.Lock()
		if variables.ProcesosEnEjecucion[cpuID] == nil {
			libres = append(libres, cpuID)
		}
		variables.ProcEjecMutex.Unlock()
	}
	variables.CPUPoolMutex.Unlock()
	return libres
}

func SetExecEnCPU(cpuID string, pcb *structs.PCB) {
	variables.ProcEjecMutex.Lock()
	variables.ProcesosEnEjecucion[cpuID] = pcb
	variables.ProcEjecMutex.Unlock()
	variables.MetricasMutex.Lock()
	ActualizarTiempoEstado(pcb)
	pcb.EstadoActual = structs.EXEC
	pcb.ME.TimesExec++
	variables.MetricasMutex.Unlock()
	variables.PCBmutex.Lock()
	pcb.RafagaEjecutadaActual = 0
	variables.PCBmutex.Unlock()
	slog.Info(fmt.Sprintf("## (%d) Pasa del estado READY al estado EXEC", pcb.PID))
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
	variables.PCBmutex.Lock()
	pcb.EstimacionRafaga = float64(alpha)*rafagaReal + (1-float64(alpha))*pcb.EstimacionRafaga
	variables.PCBmutex.Unlock()
}

func DesalojoSRT(pcbNuevo *structs.PCB) {
	var maxEstimacion int64 = -1
	var cpuADesalojar string
	var pcbADesalojar *structs.PCB

	variables.ProcEjecMutex.Lock()
	for cpuID, pcb := range variables.ProcesosEnEjecucion {
		if pcb != nil && int64(pcb.EstimacionRafaga-pcb.RafagaEjecutadaActual) > maxEstimacion {
			maxEstimacion = int64(pcb.EstimacionRafaga - pcb.RafagaEjecutadaActual)
			cpuADesalojar = cpuID
			pcbADesalojar = pcb
		}
	}
	variables.ProcEjecMutex.Unlock()

	if int64(pcbNuevo.EstimacionRafaga) < maxEstimacion && pcbADesalojar != nil {
		slog.Info(fmt.Sprintf("## (%d) - Desalojado por algoritmo SJF/SRT", pcbADesalojar.PID))
		SacarDeColaPorPID(ColaReady, pcbNuevo.PID)
		variables.SRTMutex.Lock()
		variables.SRTPendientes[cpuADesalojar] = pcbNuevo
		variables.SRTMutex.Unlock()
		EnviarInterrupcion(cpuADesalojar)
	}
}
