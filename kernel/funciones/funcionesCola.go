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

// ---------------------------- PRUEBA -----------------------------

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
	if q.Len() == 0 {
		return nil, false
	}
	q.Mu.Lock()
	item := q.Items[0]
	q.Items = q.Items[1:]
	q.Mu.Unlock()
	return item, true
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
		if proc.PCB.PID != pid {
			nueva = append(nueva, proc)
		}
	}
	q.Items = nueva
}

func EliminarDeTodasLasColas(pid uint) {
	SacarDeColaPorPID(ColaReady, pid)
	SacarDeColaPorPID(ColaBlocked, pid)
	SacarDeColaPorPID(ColaSuspBlocked, pid)
	SacarDeColaProcesoPorPID(ColaSuspReady, pid)
	SacarDeColaProcesoPorPID(ColaNew, pid)
}

func DequeueSJF(q *PCBQueue) (*structs.PCB, bool) {
	if q.Len() == 0 {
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

func ActualizarTiempoEstado(pcb *structs.PCB) {
	now := time.Now().UnixNano() // timestamp actual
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
	slog.Debug("quiero pcb mutex")
	variables.PCBmutex.Lock()
	slog.Debug("tomo pcb mutex")
	pcb := proceso.PCB
	variables.PCBmutex.Unlock()
	slog.Debug("libero pcb mutex")
	slog.Debug("quiero metricas mutex")
	variables.MetricasMutex.Lock()
	slog.Debug("tomo metricas mutex")
	ActualizarTiempoEstado(pcb)
	pcb.EstadoActual = "NEW"
	pcb.UltimoCambioEstado = time.Now().UnixNano()
	variables.MetricasMutex.Unlock()
	slog.Debug("libero metricas mutex")
	proceso.PCB.ME.TimesNew++
	slog.Info(fmt.Sprintf("## (%d) Se crea el proceso - Estado: NEW", proceso.PCB.PID))
}

func SetReady(pcb *structs.PCB) {
	estadoAnterior := pcb.EstadoActual
	slog.Debug("quiero metricas mutex")
	variables.MetricasMutex.Lock()
	slog.Debug("tomo metricas mutex")
	ActualizarTiempoEstado(pcb)
	pcb.EstadoActual = "READY"
	pcb.ME.TimesReady++
	pcb.UltimoCambioEstado = time.Now().UnixNano()
	variables.MetricasMutex.Unlock()
	slog.Debug("libero metricas mutex")

	ColaReady.Enqueue(pcb)

	if variables.KernelConfig.SchedulerAlgorithm == "SRT" {
		if len(ObtenerCPUsLibres()) == 0 {
			DesalojoSRT(pcb)
		}
	}

	slog.Info(fmt.Sprintf("## (%v) Pasa del estado %v al estado %v", pcb.PID, estadoAnterior, pcb.EstadoActual))

	go EnviarAExec()
}

func SetBlocked(pcb *structs.PCB) {
	estadoAnterior := pcb.EstadoActual
	slog.Debug("quiero procEjec mutex")
	variables.ProcEjecMutex.Lock()
	slog.Debug("tomo procEjec mutex")
	for cpuID, p := range variables.ProcesosEnEjecucion {
		if p != nil && p.PID == pcb.PID {
			delete(variables.ProcesosEnEjecucion, cpuID)
			slog.Debug(fmt.Sprintf("Proceso %d eliminado de CPU %s (pasó a BLOCKED)", pcb.PID, cpuID))
			break
		}
	}
	variables.ProcEjecMutex.Unlock()
	slog.Debug("libero procEjec mutex")
	slog.Debug("quiero cola blocked mutex")
	ColaBlocked.mu.Lock()
	slog.Debug("tomo cola blocked mutex")
	ColaBlocked.Items = append(ColaBlocked.Items, pcb)
	ColaBlocked.mu.Unlock()
	slog.Debug("libero cola blocked mutex")

	slog.Debug("quiero metricas mutex")
	variables.MetricasMutex.Lock()
	slog.Debug("tomo metricas mutex")
	ActualizarTiempoEstado(pcb)
	pcb.EstadoActual = "BLOCKED"
	pcb.ME.TimesBlocked++
	pcb.UltimoCambioEstado = time.Now().UnixNano()
	variables.MetricasMutex.Unlock()
	slog.Debug("libero metricas mutex")
	slog.Info(fmt.Sprintf("## (%v) Pasa del estado %v al estado %v", pcb.PID, estadoAnterior, pcb.EstadoActual))
}

func SetSuspBlocked(pcb *structs.PCB) {
	estadoAnterior := pcb.EstadoActual
	ColaSuspBlocked.Items = append(ColaSuspBlocked.Items, pcb)
	slog.Debug("quiero metricas mutex")
	variables.MetricasMutex.Lock()
	slog.Debug("tomo metricas mutex")
	ActualizarTiempoEstado(pcb)
	pcb.EstadoActual = "SUSP_BLOCKED"
	pcb.ME.TimesSuspBlocked++
	pcb.UltimoCambioEstado = time.Now().UnixNano()
	variables.MetricasMutex.Unlock()
	slog.Debug("libero metricas mutex")
	slog.Info(fmt.Sprintf("## (%v) Pasa del estado %v al estado %v", pcb.PID, estadoAnterior, pcb.EstadoActual))
}

func SetSuspReady(pcb *structs.PCB) {
	estadoAnterior := pcb.EstadoActual
	slog.Debug("quiero el procAsociados mutex")
	variables.ProcAsociadosMutex.Lock()
	slog.Debug("tomo el procAsociados mutex")
	proc := variables.ProcesoAsociados[pcb.PID]
	variables.ProcAsociadosMutex.Unlock()
	slog.Debug("libero el procAsociados mutex")
	InsertarPorAlgoritmoLP(&proc, ColaSuspReady)
	slog.Debug("quiero metricas mutex")
	variables.MetricasMutex.Lock()
	slog.Debug("tomo metricas mutex")
	ActualizarTiempoEstado(pcb)
	pcb.EstadoActual = "SUSP_READY"
	pcb.ME.TimesSuspReady++
	pcb.UltimoCambioEstado = time.Now().UnixNano()
	variables.MetricasMutex.Unlock()
	slog.Debug("libero metricas mutex")
	slog.Info(fmt.Sprintf("## (%v) Pasa del estado %v al estado %v", pcb.PID, estadoAnterior, pcb.EstadoActual))
}

func EstaSuspendido(pcb *structs.PCB) bool {
	if estaEnCola(ColaSuspBlocked, pcb) {
		return true
	}
	return estaEnColaProc(ColaSuspReady, pcb)
}

func estaEnCola(q *PCBQueue, pcb *structs.PCB) bool {
	for _, p := range q.Items {
		if p.PID == pcb.PID {
			return true
		}
	}
	return false
}

func estaEnColaProc(q *ProcesoQueue, pcb *structs.PCB) bool {
	for _, p := range q.Items {
		if p.PCB.PID == pcb.PID {
			return true
		}
	}
	return false
}
