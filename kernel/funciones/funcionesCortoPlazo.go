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

	for _, cpuID := range cpusLibres {
		procesoAEjecutar := ObtenerPorAlgoritmoCP()
		if procesoAEjecutar == nil {
			return
		}

		SetExecEnCPU(cpuID, procesoAEjecutar)
	}
}

func ProcesarMotivoDevolucion(respuesta globals.RespuestaCPU) {
	slog.Debug("quiero pcb mutex")
	variables.PCBmutex.Lock()
	slog.Debug("tomo pcb mutex")
	pcb, ok := variables.PCBAsociados[respuesta.PID]
	variables.PCBmutex.Unlock()
	slog.Debug("libero pcb mutex")

	if !ok || pcb == nil {
		slog.Debug("no ok o pcb es nil")
		return
	}

	switch respuesta.Motivo {
	case "EXIT":
		defer EnviarAExec()
		EnviarInterrupcion(respuesta.CpuId)
		slog.Debug("quiero pcb mutex")
		variables.PCBmutex.Lock()
		slog.Debug("tomo pcb mutex")
		if _, exists := variables.PCBAsociados[respuesta.PID]; exists {
			delete(variables.PCBAsociados, respuesta.PID)
			slog.Debug("quiero el procAsociados mutex")
			variables.ProcAsociadosMutex.Lock()
			slog.Debug("tomo el procAsociados mutex")
			delete(variables.ProcesoAsociados, respuesta.PID)
			variables.ProcAsociadosMutex.Unlock()
			slog.Debug("libero el procAsociados mutex")
		}
		variables.PCBmutex.Unlock()
		slog.Debug("libero pcb mutex")
	case "BLOCKED":
		EnviarInterrupcion(respuesta.CpuId)
		slog.Debug("quiero pcb mutex")
		variables.PCBmutex.Lock()
		slog.Debug("tomo pcb mutex")
		pcb.PC = respuesta.PC
		variables.PCBmutex.Unlock()
		slog.Debug("libero pcb mutex")
		if variables.KernelConfig.SchedulerAlgorithm == "SRT" || variables.KernelConfig.SchedulerAlgorithm == "SJF" {
			ActualizarEstimacionRafaga(pcb, respuesta.RafagaReal)
			slog.Info("%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%")
			slog.Info(fmt.Sprintf("## (%d) - Actualiza estimación de ráfaga a %f", pcb.PID, pcb.EstimacionRafaga))
			slog.Info("%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%")
		}
		slog.Debug("quiero procEjec mutex")
		variables.ProcEjecMutex.Lock()
		slog.Debug("tomo procEjec mutex")
		delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
		variables.ProcEjecMutex.Unlock()
		slog.Debug("libero procEjec mutex")
		EnviarAExec()
	case "PROXIMA_INSTRUCCION":
		slog.Debug("quiero pcb mutex")
		variables.PCBmutex.Lock()
		slog.Debug("tomo pcb mutex")
		defer slog.Debug("libero pcb mutex")
		defer variables.PCBmutex.Unlock()
		pcb.PC = respuesta.PC
		pcb.RafagaEjecutadaActual = respuesta.RafagaReal
	case "INTERRUPCION":
		slog.Debug("quiero srt mutex")
		variables.SRTMutex.Lock()
		slog.Debug("quiero srt mutex")
		proximo, ok := variables.SRTPendientes[respuesta.CpuId]
		variables.SRTMutex.Unlock()
		slog.Debug("libero srt mutex")
		if ok {
			slog.Debug("quiero metricas mutex")
			variables.SRTMutex.Lock()
			slog.Debug("tomo metricas mutex")
			delete(variables.SRTPendientes, respuesta.CpuId)
			variables.SRTMutex.Unlock()
			slog.Debug("libero metricas mutex")
			SetExecEnCPU(respuesta.CpuId, proximo)
			slog.Debug("quiero pcb mutex")
			variables.PCBmutex.Lock()
			slog.Debug("tomo pcb mutex")
			pcbDesalojado := variables.PCBAsociados[respuesta.PID]
			variables.PCBmutex.Unlock()
			slog.Debug("libero pcb mutex")
			slog.Info(fmt.Sprintf("## (%d) Pasa del estado EXEC al estado READY", pcbDesalojado.PID))
			SetReady(pcbDesalojado)
		}
	default:
		slog.Debug(fmt.Sprintf("Motivo desconocido de la CPU: %s", respuesta.Motivo))
	}
}

func ObtenerCPUsLibres() []string {
	var libres []string
	slog.Debug("quiero el cpopoolmutex")
	variables.CPUPoolMutex.Lock()
	slog.Debug("tomo el cpopoolmutex")
	for cpuID := range variables.InstanciasCPU {
		slog.Debug("quiero procEjec mutex")
		variables.ProcEjecMutex.Lock()
		slog.Debug("tomo procEjec mutex")
		if variables.ProcesosEnEjecucion[cpuID] == nil {
			libres = append(libres, cpuID)
		}
		variables.ProcEjecMutex.Unlock()
		slog.Debug("libero procEjec mutex")
	}
	variables.CPUPoolMutex.Unlock()
	slog.Debug("libero el cpopoolmutex")
	return libres
}

func SetExecEnCPU(cpuID string, pcb *structs.PCB) {
	slog.Debug("quiero procEjec mutex")
	variables.ProcEjecMutex.Lock()
	slog.Debug("tomo procEjec mutex")
	variables.ProcesosEnEjecucion[cpuID] = pcb
	variables.ProcEjecMutex.Unlock()
	slog.Debug("libero procEjec mutex")
	slog.Debug("quiero metricas mutex")
	variables.MetricasMutex.Lock()
	slog.Debug("tomo metricas mutex")
	ActualizarTiempoEstado(pcb)
	pcb.EstadoActual = structs.EXEC
	pcb.ME.TimesExec++
	variables.MetricasMutex.Unlock()
	slog.Debug("libero metricas mutex")
	slog.Debug("quiero pcb mutex")
	variables.PCBmutex.Lock()
	slog.Debug("tomo pcb mutex")
	pcb.RafagaEjecutadaActual = 0
	variables.PCBmutex.Unlock()
	slog.Debug("libero pcb mutex")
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
	slog.Debug("quiero pcb mutex")
	variables.PCBmutex.Lock()
	slog.Debug("tomo pcb mutex")
	pcb.EstimacionRafaga = float64(alpha)*rafagaReal + (1-float64(alpha))*pcb.EstimacionRafaga
	variables.PCBmutex.Unlock()
	slog.Debug("libero pcb mutex")
}

func DesalojoSRT(pcbNuevo *structs.PCB) {
	var maxEstimacion int64 = -1
	var cpuADesalojar string
	var pcbADesalojar *structs.PCB

	slog.Debug("quiero procEjec mutex")
	variables.ProcEjecMutex.Lock()
	slog.Debug("tomo procEjec mutex")
	for cpuID, pcb := range variables.ProcesosEnEjecucion {
		if pcb != nil && int64(pcb.EstimacionRafaga-pcb.RafagaEjecutadaActual) > maxEstimacion {
			maxEstimacion = int64(pcb.EstimacionRafaga - pcb.RafagaEjecutadaActual)
			cpuADesalojar = cpuID
			pcbADesalojar = pcb
		}
	}
	variables.ProcEjecMutex.Unlock()
	slog.Debug("libero procEjec mutex")

	if int64(pcbNuevo.EstimacionRafaga) < maxEstimacion && pcbADesalojar != nil {
		slog.Info(fmt.Sprintf("## (%d) - Desalojado por algoritmo SJF/SRT", pcbADesalojar.PID))
		SacarDeColaPorPID(ColaReady, pcbNuevo.PID)
		slog.Debug("quiero metricas mutex")
		variables.SRTMutex.Lock()
		slog.Debug("tomo metricas mutex")
		variables.SRTPendientes[cpuADesalojar] = pcbNuevo
		variables.SRTMutex.Unlock()
		slog.Debug("libero metricas mutex")
		EnviarInterrupcion(cpuADesalojar)
	}
}
