package funciones

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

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

func PMCPCompare(a, b *structs.PCB) bool {
	sizeProcA := variables.ProcesoAsociados[a.PID].Size
	sizeProcB := variables.ProcesoAsociados[b.PID].Size

	return sizeProcA < sizeProcB
}

var ColaNew = &ProcesoQueue{}
var ColaReady = &PCBQueue{Compare: AlgoritmoColaReady()}
var ColaBlocked = &PCBQueue{}
var ColaSuspReady = &ProcesoQueue{}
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

func (q *PCBQueue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.Items)
}

func (q *ProcesoQueue) Len() int {
	q.Mu.Lock()
	defer q.Mu.Unlock()
	return len(q.Items)
}

func SacarDeColaPorPID(q *PCBQueue, pid uint) {
	q.mu.Lock()
	defer q.mu.Unlock()
	nueva := q.Items[:0]
	for _, pcb := range q.Items {
		if pcb.PID != pid {
			nueva = append(nueva, pcb)
		}
	}
	q.Items = nueva
}

func SacarDeColaProcesoPorPID(q *ProcesoQueue, pid uint) {
	q.Mu.Lock()
	defer q.Mu.Unlock()
	nueva := q.Items[:0]
	for _, proc := range q.Items {
		proc.PCB.Mutex.Lock()
		if proc.PCB.PID != pid {
			nueva = append(nueva, proc)
		}
		proc.PCB.Mutex.Unlock()
	}
	q.Items = nueva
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

func EliminarDeTodasLasColas(pid uint) {
	SacarDeColaPorPID(ColaReady, pid)
	SacarDeColaPorPID(ColaBlocked, pid)
	SacarDeColaPorPID(ColaSuspBlocked, pid)
	SacarDeColaProcesoPorPID(ColaSuspReady, pid)
	SacarDeColaProcesoPorPID(ColaNew, pid)
}

func ActualizarTiempoEstado(pcb *structs.PCB) {
	if pcb == nil {
		return
	}
	pcb.Mutex.Lock()
	defer pcb.Mutex.Unlock()
	now := time.Now().UnixNano()
	if pcb.UltimoCambioEstado != 0 {
		result := float32(now-pcb.UltimoCambioEstado) / 1e6 // nanosegundos a milisegundos
		switch pcb.EstadoActual {
		case "NEW":
			pcb.MT.TimeSpentNew += result
		case "READY":
			pcb.MT.TimeSpentReady += result
		case "EXEC":
			pcb.MT.TimeSpentExec += result
		case "BLOCKED":
			pcb.MT.TimeSpentBlocked += result
		case "SUSP_READY":
			pcb.MT.TimeSpentSuspReady += result
		case "SUSP_BLOCKED":
			pcb.MT.TimeSpentSuspBlocked += result
		case "EXIT":
			pcb.MT.TimeSpentExit += result
		}
	}
	pcb.UltimoCambioEstado = now
}

func SetNew(proceso structs.Proceso) {
	pcb := proceso.PCB
	ActualizarTiempoEstado(pcb)
	pcb.Mutex.Lock()
	pcb.EstadoActual = "NEW"
	pcb.UltimoCambioEstado = time.Now().UnixNano()
	pcb.ME.TimesNew++
	slog.Info(fmt.Sprintf("## (%d) Se crea el proceso - Estado: NEW", proceso.PCB.PID))
	pcb.Mutex.Unlock()
}

func SetReady(pcb *structs.PCB) {
	pcb.Mutex.Lock()
	estadoAnterior := pcb.EstadoActual
	pcb.Mutex.Unlock()
	ActualizarTiempoEstado(pcb)

	pcb.Mutex.Lock()
	pcb.EstadoActual = "READY"
	pcb.ME.TimesReady++
	pcb.UltimoCambioEstado = time.Now().UnixNano()
	pcb.Mutex.Unlock()

	ColaReady.Enqueue(pcb)

	if variables.KernelConfig.SchedulerAlgorithm == "SRT" {
		if len(ObtenerCPUsLibres()) == 0 {
			DesalojoSRT(pcb)
		}
	}

	pcb.Mutex.Lock()
	slog.Info(fmt.Sprintf("## (%v) Pasa del estado %v al estado %v", pcb.PID, estadoAnterior, pcb.EstadoActual))
	pcb.Mutex.Unlock()

	go EnviarAExec()
}

func SetBlocked(pcb *structs.PCB) {
	pcb.Mutex.Lock()
	estadoAnterior := pcb.EstadoActual
	pcb.Mutex.Unlock()
	variables.ProcEjecMutex.Lock()
	for cpuID, p := range variables.ProcesosEnEjecucion {
		if p != nil && p.PID == pcb.PID {
			delete(variables.ProcesosEnEjecucion, cpuID)
			slog.Debug(fmt.Sprintf("Proceso %d eliminado de CPU %s (pasó a BLOCKED)", pcb.PID, cpuID))
			break
		}
	}
	variables.ProcEjecMutex.Unlock()
	ColaBlocked.mu.Lock()
	ColaBlocked.Items = append(ColaBlocked.Items, pcb)
	ColaBlocked.mu.Unlock()
	ActualizarTiempoEstado(pcb)
	pcb.Mutex.Lock()
	pcb.EstadoActual = "BLOCKED"
	pcb.ME.TimesBlocked++
	pcb.UltimoCambioEstado = time.Now().UnixNano()
	slog.Info(fmt.Sprintf("## (%v) Pasa del estado %v al estado %v", pcb.PID, estadoAnterior, pcb.EstadoActual))
	pcb.Mutex.Unlock()
}

func SetSuspBlocked(pcb *structs.PCB) {
	pcb.Mutex.Lock()
	estadoAnterior := pcb.EstadoActual
	pcb.Mutex.Unlock()
	ColaSuspBlocked.mu.Lock()
	ColaSuspBlocked.Items = append(ColaSuspBlocked.Items, pcb)
	ColaSuspBlocked.mu.Unlock()

	ActualizarTiempoEstado(pcb)
	pcb.Mutex.Lock()
	pcb.EstadoActual = "SUSP_BLOCKED"
	pcb.ME.TimesSuspBlocked++
	pcb.UltimoCambioEstado = time.Now().UnixNano()
	slog.Info(fmt.Sprintf("## (%v) Pasa del estado %v al estado %v", pcb.PID, estadoAnterior, pcb.EstadoActual))
	pcb.Mutex.Unlock()
}

func SetSuspReady(pcb *structs.PCB) {
	pcb.Mutex.Lock()
	estadoAnterior := pcb.EstadoActual
	pcb.Mutex.Unlock()
	variables.ProcAsociadosMutex.Lock()
	proc := variables.ProcesoAsociados[pcb.PID]
	variables.ProcAsociadosMutex.Unlock()
	InsertarPorAlgoritmoLP(&proc, ColaSuspReady)
	ActualizarTiempoEstado(pcb)
	pcb.Mutex.Lock()
	pcb.EstadoActual = "SUSP_READY"
	pcb.ME.TimesSuspReady++
	pcb.UltimoCambioEstado = time.Now().UnixNano()
	slog.Info(fmt.Sprintf("## (%v) Pasa del estado %v al estado %v", pcb.PID, estadoAnterior, pcb.EstadoActual))
	pcb.Mutex.Unlock()
}

func EstaSuspendido(pcb *structs.PCB) bool {
	if estaEnCola(ColaSuspBlocked, pcb) {
		return true
	}
	return estaEnColaProc(ColaSuspReady, pcb)
}

func estaEnCola(q *PCBQueue, pcb *structs.PCB) bool {
	q.mu.Lock()
	for _, p := range q.Items {
		if p.PID == pcb.PID {
			q.mu.Unlock()
			return true
		}
	}
	q.mu.Unlock()
	return false
}

func estaEnColaProc(q *ProcesoQueue, pcb *structs.PCB) bool {
	q.Mu.Lock()
	for _, p := range q.Items {
		if p.PCB.PID == pcb.PID {
			q.Mu.Unlock()
			return true
		}
	}
	q.Mu.Unlock()
	return false
}
