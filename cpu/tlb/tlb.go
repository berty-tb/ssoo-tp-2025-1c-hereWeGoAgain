package tlb

import (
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
}

type RespuestaTLB bool

const (
	TLBHit  RespuestaTLB = true
	TLBMiss RespuestaTLB = false
)

func (t *TLB) EstaHabilitada() bool {
	return t.Capacidad > 0
}

func (t *TLB) AgregarEntrada(pagina, frame uint) {
	if !t.EstaHabilitada() {
		return
	}

	for i, entrada := range t.Entradas {
		if entrada.Pagina == pagina {
			t.Entradas[i].UltimoAcceso = time.Now()
			return
		}
	}

	nuevaEntrada := EntradaTLB{
		Pagina:         pagina,
		Frame:          frame,
		UltimoAcceso:   time.Now(),
		TiempoCreacion: time.Now(),
	}

	if len(t.Entradas) < t.Capacidad {
		t.Entradas = append(t.Entradas, nuevaEntrada)
	} else {
		indice := t.eliminarEntrada()
		t.Entradas[indice] = nuevaEntrada
	}
}

func (t *TLB) eliminarEntrada() int {
	var indiceEliminado int

	switch t.Reemplazo {
	case "FIFO":
		indiceMasAntiguo := 0
		masAntiguo := t.Entradas[0].TiempoCreacion
		for i, e := range t.Entradas {
			if e.TiempoCreacion.Before(masAntiguo) {
				indiceMasAntiguo = i
				masAntiguo = e.TiempoCreacion
			}
		}
		indiceEliminado = indiceMasAntiguo

	case "LRU":
		indiceMasViejo := 0
		masViejo := t.Entradas[0].UltimoAcceso
		for i, e := range t.Entradas {
			if e.UltimoAcceso.Before(masViejo) {
				indiceMasViejo = i
				masViejo = e.UltimoAcceso
			}
		}
		indiceEliminado = indiceMasViejo
	}
	return indiceEliminado
}

func (t *TLB) BuscarEntrada(pagina uint) (uint, RespuestaTLB) {
	if !t.EstaHabilitada() {
		return 0, TLBMiss // TLB está deshabilitada
	}

	for i := range t.Entradas {
		if t.Entradas[i].Pagina == pagina {
			t.Entradas[i].UltimoAcceso = time.Now()
			return t.Entradas[i].Frame, TLBHit
		}
	}
	return 0, TLBMiss
}

func (t *TLB) LimpiarTLB() {
	if !t.EstaHabilitada() {
		return // TLB deshabilitada, no hay nada que limpiar
	}
	t.Entradas = make([]EntradaTLB, 0, t.Capacidad)
}
