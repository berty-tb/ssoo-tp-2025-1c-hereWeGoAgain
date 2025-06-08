package funciones

import (
	"fmt"
	"log"
	"net/http"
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

// SJFCompare TODO: Implementar SJFCompare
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
	q.mu.Lock()
	defer q.mu.Unlock()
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
	q.mu.Lock()
	defer q.mu.Unlock()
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
		cpuLibres := ObtenerCPUsLibres()
		if len(cpuLibres) > 0 {
			// buscamos el proceso con mayor ráfaga restante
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
				EnviarInterrupcion(cpuIDmax) // no esta hecha la función
				// falta check interrupt
				log.Printf("## (%d) - Desalojado por algoritmo SJF/SRT", pcbMax.PID)
			}
		}
	}

	EnviarAExec()
}

func SetExit(pcb *structs.PCB) {
	ColaExit.Items = append(ColaExit.Items, pcb)
	pcb.ME.TimesExit++
}

func SetBlocked(pcb *structs.PCB) {
	ColaBlocked.Items = append(ColaBlocked.Items, pcb)
	pcb.ME.TimesBlocked++
}

func SetSuspBlocked(pcb *structs.PCB) {
	ColaSuspBlocked.Items = append(ColaSuspBlocked.Items, pcb)
	pcb.ME.TimesSuspBlocked++
}

func SetSuspReady(pcb *structs.PCB) {
	ColaSuspReady.Items = append(ColaSuspReady.Items, pcb)
	pcb.ME.TimesSuspReady++
}

func EnviarInterrupcion(cpuID string) {
	cpu := variables.InstanciasCPU[cpuID]
	url := fmt.Sprintf("http://%s:%d/interrupcion", cpu.IP, cpu.Puerto)

	resp, err := http.Post(url, "", nil)
	if err != nil {
		log.Printf("Error al enviar interrupción a la CPU %s: %v", cpuID, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("Error al enviar interrupción a la CPU %s: %s: %d: %s", cpuID, cpu.IP, cpu.Puerto, resp.Status)
		return
	}
	log.Printf("Interrupción enviada a la CPU %s", cpuID)

}
