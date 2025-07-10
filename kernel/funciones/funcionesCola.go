package funciones

import (
	"log"
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

type PCBCompareFunc func(a, b *structs.PCB) bool

type PCBQueue struct {
	Items   []*structs.PCB
	mu      sync.Mutex
	Compare PCBCompareFunc
}
type ProcesoQueue struct {
	Items []*structs.Proceso
	Mu    sync.Mutex
}

func FIFOCompare(a, b *structs.PCB) bool { return false }

func SJFCompare(a, b *structs.PCB) bool { // ver?
	return a.EstimacionRafaga < b.EstimacionRafaga
}

var ColaNew = &ProcesoQueue{}
var ColaReady = &PCBQueue{Compare: FIFOCompare}
var ColaBlocked = &PCBQueue{}
var ColaExit = &PCBQueue{}
var ColaSuspReady = &PCBQueue{Compare: FIFOCompare}
var ColaSuspBlocked = &PCBQueue{}

func (q *PCBQueue) Enqueue(pcb *structs.PCB) {
	if q.Compare == nil || len(q.Items) == 0 {
		q.Items = append(q.Items, pcb)
		return
	}
	idx := 0
	for idx < len(q.Items) && q.Compare(q.Items[idx], pcb) {
		idx++
	}
	q.Items = append(q.Items, nil)
	copy(q.Items[idx+1:], q.Items[idx:])
	q.Items[idx] = pcb
}

func (q *PCBQueue) Dequeue() (*structs.PCB, bool) {
	if len(q.Items) == 0 {
		return nil, false
	}
	item := q.Items[0]
	q.Items = q.Items[1:]
	return item, true
}

func (q *PCBQueue) Len() int {
	return len(q.Items)
}

func (q *ProcesoQueue) Enqueue(proc *structs.Proceso) {
	q.Items = append(q.Items, proc) // FIFO puro
}

func (q *ProcesoQueue) Dequeue() (*structs.Proceso, bool) {
	if len(q.Items) == 0 {
		return nil, false
	}
	item := q.Items[0]
	q.Items = q.Items[1:]
	return item, true
}

func (q *ProcesoQueue) Len() int {
	return len(q.Items)
}

func DequeueSJF(q *PCBQueue) (*structs.PCB, bool) {
	if len(q.Items) == 0 {
		return nil, false
	}
	var menor *structs.PCB
	var idxMenor int
	for idx, pcb := range q.Items {
		if menor == nil || pcb.EstimacionRafaga < menor.EstimacionRafaga {
			menor = pcb
			idxMenor = idx
		}
	}
	q.Items = append(q.Items[:idxMenor], q.Items[idxMenor+1:]...)
	return menor, true
}

func SetNew(proceso structs.Proceso) {
	variables.MetricasMutex.Lock()
	proceso.PCB.ME.TimesNew++
	variables.MetricasMutex.Unlock()
	log.Printf("## (%d) Se crea el proceso - Estado: NEW", proceso.PCB.PID)
}

func SetReady(pcb *structs.PCB) {
	ColaReady.Enqueue(pcb)

	variables.MetricasMutex.Lock()
	pcb.ME.TimesReady++
	variables.MetricasMutex.Unlock()

	if variables.KernelConfig.SchedulerAlgorithm == "SRT" {
		desalojoSRT(pcb)
	}

	go EnviarAExec()
}

func SetBlocked(pcb *structs.PCB) {
	variables.ProcEjecMutex.Lock()
	for cpuID, p := range variables.ProcesosEnEjecucion {
		if p != nil && p.PID == pcb.PID {
			delete(variables.ProcesosEnEjecucion, cpuID)
			log.Printf("Proceso %d eliminado de CPU %s (pasó a BLOCKED)", pcb.PID, cpuID)
			break
		}
	}
	variables.ProcEjecMutex.Unlock()
	ColaBlocked.mu.Lock()
	ColaBlocked.Items = append(ColaBlocked.Items, pcb)
	ColaBlocked.mu.Unlock()
	variables.MetricasMutex.Lock()
	pcb.ME.TimesBlocked++
	variables.MetricasMutex.Unlock()
}

func SetSuspBlocked(pcb *structs.PCB) {
	ColaSuspBlocked.Items = append(ColaSuspBlocked.Items, pcb)
	variables.MetricasMutex.Lock()
	pcb.ME.TimesSuspBlocked++
	variables.MetricasMutex.Unlock()
}

func SetSuspReady(pcb *structs.PCB) {
	ColaSuspReady.Items = append(ColaSuspReady.Items, pcb)
	variables.MetricasMutex.Lock()
	pcb.ME.TimesSuspReady++
	variables.MetricasMutex.Unlock()
}

func SetExit(pcb *structs.PCB) {
	ColaExit.Items = append(ColaExit.Items, pcb)
	variables.MetricasMutex.Lock()
	pcb.ME.TimesExit++
	variables.MetricasMutex.Unlock()
}

func EstaSuspendido(pcb *structs.PCB) bool {
	if estaEnCola(ColaSuspBlocked, pcb) {
		return true
	}
	return estaEnCola(ColaSuspReady, pcb)
}

func estaEnCola(q *PCBQueue, pcb *structs.PCB) bool {
	for _, p := range q.Items {
		if p.PID == pcb.PID {
			return true
		}
	}
	return false
}
