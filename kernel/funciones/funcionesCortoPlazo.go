package funciones

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func EnviarAExec() {
	cpusLibres := ObtenerCPUsLibres()

	if len(cpusLibres) == 0 {
		log.Println("No hay CPUs libres para ejecutar procesos")
		return
	}

	if len(ColaReady.Items) == 0 {
		log.Println("No hay procesos en READY para ejecutar")
		return
	}

	for _, cpuID := range cpusLibres {
		procesoAEjecutar := ObtenerPorAlgoritmoCP()
		if procesoAEjecutar == nil {
			log.Println("No se pudo obtener un proceso para ejecutar")
			return
		}

		SetExecEnCPU(cpuID, procesoAEjecutar)
		log.Printf("## (%d) Pasa del estado READY al estado EXEC en CPU %s", procesoAEjecutar.PID, cpuID)
		EnviarInterfazProceso(cpuID, procesoAEjecutar.PID)
	}
}

func ProcesarMotivoDevolucion(respuesta globals.RespuestaCPU) {
	pcb := variables.PCBAsociados[respuesta.PID]
	switch respuesta.Motivo {
	case "EXIT":
		EnviarInterrupcion(respuesta.CpuId)
		delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
		delete(variables.PCBAsociados, respuesta.PID)
		EnviarAExec()
	case "BLOCKED":
		ActualizarEstimacionRafaga(pcb, respuesta.RafagaReal)
		delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
		SetBlocked(pcb)
		EnviarAExec()
	case "PROXIMA_INSTRUCCION":
	default:
		log.Printf("Motivo desconocido de la CPU: %s", respuesta.Motivo)
	}
}

func ObtenerCPUsLibres() []string {
	var libres []string
	for cpuID := range variables.InstanciasCPU {
		if variables.ProcesosEnEjecucion[cpuID] == nil {
			libres = append(libres, cpuID)
		}
	}
	return libres
}

func SetExecEnCPU(cpuID string, pcb *structs.PCB) {
	variables.ProcesosEnEjecucion[cpuID] = pcb
	pcb.ME.TimesExec++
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
		log.Fatalf("Algoritmo de planificación no válido: %s", variables.KernelConfig.SchedulerAlgorithm)
	}
	return nil
}

func ActualizarEstimacionRafaga(pcb *structs.PCB, rafagaReal float64) {
	alpha := variables.KernelConfig.Alpha
	pcb.EstimacionRafaga = float64(alpha)*rafagaReal + (1-float64(alpha))*pcb.EstimacionRafaga // (fórmula de SJF)
	pcb.RafagaRestante = pcb.EstimacionRafaga
}

func desalojoSRT(pcb *structs.PCB) {
	cpuLibres := ObtenerCPUsLibres()
	if len(cpuLibres) > 0 {
		// buscamos el proceso en ejecucion con mayor ráfaga restante
		var maxRestante float64 = -1
		var cpuIDmax string
		var pcbMax *structs.PCB

		for cpuID, pcbExec := range variables.ProcesosEnEjecucion {
			if pcbExec != nil && pcbExec.RafagaRestante > maxRestante {
				maxRestante = pcbExec.RafagaRestante
				cpuIDmax = cpuID
				pcbMax = pcbExec
			}
		}
		// si el proceso en ejecución tiene ráfaga restante mayor al nuevo, se desaloja
		if pcbMax != nil && pcb.RafagaRestante < pcbMax.RafagaRestante {
			EnviarInterrupcion(cpuIDmax)
			log.Printf("## (%d) - Desalojado por algoritmo SJF/SRT", pcbMax.PID)
		}
	}
}
