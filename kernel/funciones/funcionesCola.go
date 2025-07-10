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
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.Items) == 0 {
		return nil, false
	}
	item := q.Items[0]
	q.Items = q.Items[1:]
	return item, true
}

func (q *PCBQueue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.Items)
}

func (q *ProcesoQueue) Enqueue(proc *structs.Proceso) {
	q.Mu.Lock()
	defer q.Mu.Unlock()
	q.Items = append(q.Items, proc) // FIFO puro
}

func (q *ProcesoQueue) Dequeue() (*structs.Proceso, bool) {
	q.Mu.Lock()
	defer q.Mu.Unlock()
	if len(q.Items) == 0 {
		return nil, false
	}
	item := q.Items[0]
	q.Items = q.Items[1:]
	return item, true
}

func (q *ProcesoQueue) Len() int {
	q.Mu.Lock()
	defer q.Mu.Unlock()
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

// SetNew TODO
// pcb.MT.TimeSpentNew = ... ??? como manejamos esto?
func SetNew(proceso structs.Proceso) {
	proceso.PCB.ME.TimesNew++
	log.Printf("## (%d) Se crea el proceso - Estado: NEW", proceso.PCB.PID)
}

func SetReady(pcb *structs.PCB) {
	ColaReady.Enqueue(pcb)

	pcb.ME.TimesReady++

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
	pcb.ME.TimesBlocked++
	ColaBlocked.mu.Unlock()
}

func SetSuspBlocked(pcb *structs.PCB) {
	ColaSuspBlocked.mu.Lock()
	ColaSuspBlocked.Items = append(ColaSuspBlocked.Items, pcb)
	pcb.ME.TimesSuspBlocked++
	ColaSuspBlocked.mu.Unlock()
}

func SetSuspReady(pcb *structs.PCB) {
	log.Printf("TOMO LOCK DE COLA SUSP READY 2")
	ColaSuspReady.mu.Lock()
	log.Printf("ENTRO AL LOCK DE COLA SUSP READY 2")
	ColaSuspReady.Items = append(ColaSuspReady.Items, pcb)
	pcb.ME.TimesSuspReady++
	ColaSuspReady.mu.Unlock()
	log.Printf("LIBERO LOCK DE COLA SUSP READY 2")
}

func SetExit(pcb *structs.PCB) {
	ColaExit.Items = append(ColaExit.Items, pcb)
	pcb.ME.TimesExit++
}

func EstaSuspendido(pcb *structs.PCB) bool {
	log.Printf("TOMO LOCK DE COLA SUSP BLOCKED 1")
	ColaSuspBlocked.mu.Lock()
	log.Printf("ENTRO LOCK DE COLA SUSP BLOCKED 1")
	defer func() {
		ColaSuspBlocked.mu.Unlock()
		log.Printf("LIBERO LOCK DE COLA SUSP BLOCKED 1")
	}()

	for _, p := range ColaSuspBlocked.Items {
		if p.PID == pcb.PID {
			return true
		}
	}
	ColaSuspReady.mu.Lock()
	defer ColaSuspReady.mu.Unlock()
	for _, p := range ColaSuspReady.Items {
		if p.PID == pcb.PID {
			return true
		}
	}
	return false
}
