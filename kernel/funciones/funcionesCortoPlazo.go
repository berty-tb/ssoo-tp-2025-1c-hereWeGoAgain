package funciones

import (
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
	"log"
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
		EnviarAExec()
	case "BLOCKED":
		EnviarInterrupcion(respuesta.CpuId)
		variables.PCBmutex.Lock()
		pcb.PC = respuesta.PC
		variables.PCBmutex.Unlock()
		if variables.KernelConfig.SchedulerAlgorithm == "SRT" || variables.KernelConfig.SchedulerAlgorithm == "SJF" {
			ActualizarEstimacionRafaga(pcb, respuesta.RafagaReal)
		}
		variables.ProcEjecMutex.Lock()
		delete(variables.ProcesosEnEjecucion, respuesta.CpuId)
		variables.ProcEjecMutex.Unlock()
		EnviarAExec()
	case "PROXIMA_INSTRUCCION":
		if variables.KernelConfig.SchedulerAlgorithm == "SRT" || variables.KernelConfig.SchedulerAlgorithm == "SJF" {
			ActualizarEstimacionRafaga(pcb, respuesta.RafagaReal)
		}
		variables.PCBmutex.Lock()
		pcb.PC = respuesta.PC
		variables.PCBmutex.Unlock()
		if variables.KernelConfig.SchedulerAlgorithm == "SRT" {
			desalojoSRT(respuesta)
		}
	case "INTERRUPCION":
		log.Printf("## Llega interrupción al puerto Interrupt de Kernel %s", respuesta.CpuId)
		variables.SRTMutex.Lock()
		proximo, ok := variables.SRTPendientes[respuesta.CpuId]
		variables.SRTMutex.Unlock()
		if ok {
			log.Printf("¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬¬")
			log.Printf("## Proceso (%d) pasa del estado SRT al estado EXEC en CPU %s", proximo.PID, respuesta.CpuId)
			variables.SRTMutex.Lock()
			delete(variables.SRTPendientes, respuesta.CpuId)
			variables.SRTMutex.Unlock()
			SetExecEnCPU(respuesta.CpuId, proximo)
		}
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
	variables.MetricasMutex.Lock()
	pcb.ME.TimesExec++
	variables.MetricasMutex.Unlock()
	log.Printf("## (%d) Pasa del estado READY al estado EXEC en CPU %s", pcb.PID, cpuID)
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
		ColaReady.mu.Lock()
		proceso, ok := DequeueSJF(ColaReady)
		ColaReady.mu.Unlock()
		if !ok {
			return nil
		}
		return proceso
	default:
		log.Fatalf("Algoritmo de planificación no válido: %s", variables.KernelConfig.SchedulerAlgorithm)
	}
	return nil
}

func ActualizarEstimacionRafaga(pcb *structs.PCB, rafagaReal int) {
	alpha := variables.KernelConfig.Alpha
	variables.PCBmutex.Lock()
	log.Printf("Estimación anterior: %v Rafaga Real: %v", pcb.EstimacionRafaga, rafagaReal)
	pcb.EstimacionRafaga = float64(alpha)*float64(rafagaReal) + (1-float64(alpha))*pcb.EstimacionRafaga // (fórmula de SJF)
	pcb.RafagaRestante = pcb.EstimacionRafaga
	log.Printf("Estimación actualizada: %v", pcb.RafagaRestante)
	variables.PCBmutex.Unlock()
}

func desalojoSRT(respuesta globals.RespuestaCPU) {
	if ColaReady.Len() > 0 && len(ObtenerCPUsLibres()) == 0 {
		proc, _ := DequeueSJF(ColaReady)

		variables.PCBmutex.Lock()
		procEjec := variables.PCBAsociados[respuesta.PID]
		variables.PCBmutex.Unlock()

		if procEjec.EstimacionRafaga > proc.EstimacionRafaga {
			log.Printf("@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@")
			log.Printf("## Proceso (%d) será desalojado por SRT. Entra proceso (%d) en CPU: (%s)", procEjec.PID, proc.PID, respuesta.CpuId)
			log.Printf("@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@")

			variables.SRTMutex.Lock()
			variables.SRTPendientes[respuesta.CpuId] = proc
			variables.SRTMutex.Unlock()

			log.Printf("llegue")
			EnviarInterrupcion(respuesta.CpuId)
			SetReady(procEjec)
			return
		}
		ColaReady.Enqueue(proc)
	}
}

func DesalojoSRTv2(pcbNuevo *structs.PCB) {
	cpusLibres := ObtenerCPUsLibres()
	if len(cpusLibres) > 0 {
		return
	}
	var maxEstimacion int64 = -1
	var cpuADesalojar string
	var pcbADesalojar *structs.PCB

	for cpuID, pcb := range variables.ProcesosEnEjecucion {
		if pcb != nil && int64(pcb.EstimacionRafaga) > maxEstimacion {
			maxEstimacion = int64(pcb.EstimacionRafaga)
			cpuADesalojar = cpuID
			pcbADesalojar = pcb
		}
	}

	if int64(pcbNuevo.EstimacionRafaga) < maxEstimacion {
		//mandar interrupción?

		SetExecEnCPU(cpuADesalojar, pcbNuevo)
		log.Printf("## (%d) - Desalojado por algoritmo SJF/SRT", pcbADesalojar.PID)
	}
}
