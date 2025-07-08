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
	variables.PCBmutex.Lock()
	pcb := variables.PCBAsociados[respuesta.PID]
	variables.PCBmutex.Unlock()

	switch respuesta.Motivo {
	case "EXIT":
		EnviarInterrupcion(respuesta.CpuId)
		variables.ProcEjecMutex.Lock()
		delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
		variables.ProcEjecMutex.Unlock()
		variables.PCBmutex.Lock()
		delete(variables.PCBAsociados, respuesta.PID)
		variables.PCBmutex.Unlock()
		EnviarAExec()
	case "BLOCKED":
		ActualizarEstimacionRafaga(pcb, respuesta.RafagaReal)
		variables.ProcEjecMutex.Lock()
		delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
		variables.ProcEjecMutex.Unlock()
		SetBlocked(pcb)
		EnviarAExec()
	case "PROXIMA_INSTRUCCION":
	default:
		log.Printf("Motivo desconocido de la CPU: %s", respuesta.Motivo)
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

func desalojoSRT(nuevo *structs.PCB) {
	var pcbAEjecutar *structs.PCB = nil
	var cpuIDDesalojar string
	var maxRafaga float64 = -1

	variables.ProcEjecMutex.Lock()
	for cpuID, enEjecucion := range variables.ProcesosEnEjecucion {
		if enEjecucion != nil && enEjecucion.RafagaRestante > maxRafaga {
			maxRafaga = enEjecucion.RafagaRestante
			pcbAEjecutar = enEjecucion
			cpuIDDesalojar = cpuID
		}
	}
	variables.ProcEjecMutex.Unlock()

	if pcbAEjecutar != nil && nuevo.RafagaRestante < pcbAEjecutar.RafagaRestante {
		EnviarInterrupcion(cpuIDDesalojar)
		log.Printf("## (%d) será desalojado por SRT. Entra proceso (%d)", pcbAEjecutar.PID, nuevo.PID)
	}
}
