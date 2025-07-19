package tlb

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"log/slog"
	"sync"
	"time"
)

var TLBCpu TLB

type EntradaTLB struct {
	Pagina         uint
	Frame          uint
	UltimoAcceso   time.Time
	TiempoCreacion time.Time
}

type TLB struct {
	Entradas  []EntradaTLB
	Capacidad int
	Reemplazo string
	PID       uint
	Mutex     sync.Mutex
}

type RespuestaTLB bool

const (
	TLBHit  RespuestaTLB = true
	TLBMiss RespuestaTLB = false
)

func (t *TLB) EstaHabilitada() bool {
	t.Mutex.Lock()
	defer t.Mutex.Unlock()
	return t.Capacidad > 0
}

func (t *TLB) logTLB() {
	var contenido []string
	t.Mutex.Lock()
	capacidad := t.Capacidad
	t.Mutex.Unlock()

	for i := 0; i < capacidad; i++ {
		t.Mutex.Lock()
		lenEntradas := len(t.Entradas)
		t.Mutex.Unlock()

		if i < lenEntradas {
			t.Mutex.Lock()
			pagina := t.Entradas[i].Pagina
			t.Mutex.Unlock()
			contenido = append(contenido, fmt.Sprintf("Pag %d", pagina))
		} else {
			contenido = append(contenido, "-")
		}
	}
	t.Mutex.Lock()
	slog.Debug(fmt.Sprintf("PID: %v - TLB Estado: %v", t.PID, contenido))
	t.Mutex.Unlock()
}

func (t *TLB) AgregarEntrada(pagina, frame uint) {
	if !t.EstaHabilitada() {
		return
	}

	t.Mutex.Lock()
	entradas := t.Entradas
	t.Mutex.Unlock()
	for i, entrada := range entradas {
		if entrada.Pagina == pagina {
			t.Mutex.Lock()
			t.Entradas[i].UltimoAcceso = time.Now()
			t.Mutex.Unlock()
			return
		}
	}

	nuevaEntrada := EntradaTLB{
		Pagina:         pagina,
		Frame:          frame,
		UltimoAcceso:   time.Now(),
		TiempoCreacion: time.Now(),
	}

	t.Mutex.Lock()
	lenEntrada := len(t.Entradas)
	capacidad := t.Capacidad
	t.Mutex.Unlock()

	if lenEntrada < capacidad {
		t.Mutex.Lock()
		t.Entradas = append(t.Entradas, nuevaEntrada)
		t.Mutex.Unlock()
	} else {
		indice := t.eliminarEntrada()
		t.Mutex.Lock()
		t.Entradas[indice] = nuevaEntrada
		t.Mutex.Unlock()
	}
	t.logTLB()
}

func (t *TLB) eliminarEntrada() int {
	var indiceEliminado int

	t.Mutex.Lock()
	reemplazo := t.Reemplazo
	t.Mutex.Unlock()

	switch reemplazo {
	case "FIFO":
		indiceMasAntiguo := 0
		t.Mutex.Lock()
		masAntiguo := t.Entradas[0].TiempoCreacion
		entradas := t.Entradas
		t.Mutex.Unlock()
		for i, e := range entradas {
			if e.TiempoCreacion.Before(masAntiguo) {
				indiceMasAntiguo = i
				masAntiguo = e.TiempoCreacion
			}
		}
		indiceEliminado = indiceMasAntiguo

	case "LRU":
		indiceMasViejo := 0
		t.Mutex.Lock()
		masViejo := t.Entradas[0].UltimoAcceso
		entradas := t.Entradas
		t.Mutex.Unlock()
		for i, e := range entradas {
			if e.UltimoAcceso.Before(masViejo) {
				indiceMasViejo = i
				masViejo = e.UltimoAcceso
			}
		}
		indiceEliminado = indiceMasViejo
	}

	t.Mutex.Lock()
	slog.Debug(fmt.Sprintf("PID: %v - TLB Reemplazo - Página %v eliminada de la TLB con el algoritmo %v", t.PID, t.Entradas[indiceEliminado].Pagina, variables.CPUConfig.TlbReplacement))
	t.Mutex.Unlock()

	return indiceEliminado
}

func (t *TLB) BuscarEntrada(pagina uint) (uint, RespuestaTLB) {
	if !t.EstaHabilitada() {
		return 0, TLBMiss // TLB está deshabilitada
	}
	t.Mutex.Lock()
	for i := range t.Entradas {
		if t.Entradas[i].Pagina == pagina {
			t.Entradas[i].UltimoAcceso = time.Now()
			frame := t.Entradas[i].Frame
			t.Mutex.Unlock()
			return frame, TLBHit
		}
	}
	t.Mutex.Unlock()
	return 0, TLBMiss
}

func (t *TLB) LimpiarTLB() {
	if !t.EstaHabilitada() {
		return // TLB deshabilitada, no hay nada que limpiar
	}
	t.Mutex.Lock()
	t.Entradas = make([]EntradaTLB, 0, t.Capacidad)
	t.Mutex.Unlock()
}
