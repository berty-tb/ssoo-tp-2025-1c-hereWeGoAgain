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
	switch respuesta.Motivo {
	case "EXIT":
		delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
		EnviarAExec()
	case "BLOCKED":
		delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
		SetBlocked(variables.PCBAsociados[respuesta.PID])
		EnviarAExec()
	case "PROXIMA_INSTRUCCION":
		EnviarInterfazProceso(respuesta.CpuId, respuesta.PID)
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
	case "SJF":
		// TODO: lógica SJF
	case "SRT":
		// TODO: lógica SRT
	default:
		log.Fatalf("Algoritmo de planificación no válido: %s", variables.KernelConfig.SchedulerAlgorithm)
	}
	return nil
}
