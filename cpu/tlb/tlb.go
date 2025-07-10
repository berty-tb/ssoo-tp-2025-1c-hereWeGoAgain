package tlb

import (
	"log"
	"slices"
	"time"
)

type EntradaTLB struct {
	Pagina       uint
	Frame        uint
	UltimoAcceso time.Time // Para LRU
}

type TLB struct {
	Entradas  []EntradaTLB
	Capacidad int
	Reemplazo string // FIFO o LRU
}

type RespuestaTLB bool

const (
	TLBHit  RespuestaTLB = true
	TLBMiss RespuestaTLB = false
)

func (t *TLB) EstaHabilitada() bool {
	return t.Capacidad > 0
}

// ============ AGREGAR ENTRADA ============ //

func (t *TLB) AgregarEntrada(pagina, frame uint) {
	if !t.EstaHabilitada() {
		return // TLB está deshabilitada, no se agrega la entrada
	}

	// Si la entrada ya existe (no se si hace falta, pero lo dejo por si acaso)
	for i, entrada := range t.Entradas {
		if entrada.Pagina == pagina {
			t.Entradas[i].UltimoAcceso = time.Now()
			return
		}
	}

	// Si la entrada no existe, se verifica la capacidad y se agrega la nueva entrada
	if len(t.Entradas) >= t.Capacidad {
		t.eliminarEntrada()
	}

	t.Entradas = append(t.Entradas, EntradaTLB{
		Pagina:       pagina,
		Frame:        frame,
		UltimoAcceso: time.Now(),
	})
}

func (t *TLB) eliminarEntrada() {
	var entradaEliminada int
	var paginaEliminada uint

	switch t.Reemplazo {
	case "FIFO":
		paginaEliminada = t.Entradas[0].Pagina // Guardar antes de eliminar
		t.Entradas = t.Entradas[1:]
		entradaEliminada = 0

	case "LRU":
		indiceMasViejo := 0
		masViejo := t.Entradas[0].UltimoAcceso
		for i, e := range t.Entradas {
			if e.UltimoAcceso.Before(masViejo) {
				indiceMasViejo = i
				masViejo = e.UltimoAcceso
			}
		}
		paginaEliminada = t.Entradas[indiceMasViejo].Pagina
		t.Entradas = slices.Delete(t.Entradas, indiceMasViejo, indiceMasViejo+1)
		entradaEliminada = indiceMasViejo
	}

	log.Printf("TLB Reemplazo - Entrada %v eliminada (Pagina %v)", entradaEliminada, paginaEliminada)
}

// ============ BUSCAR ENTRADA ============ //

func (t *TLB) BuscarEntrada(pagina uint) (uint, RespuestaTLB) {
	if !t.EstaHabilitada() {
		return 0, TLBMiss // TLB está deshabilitada
	}

	for i := range t.Entradas {
		if t.Entradas[i].Pagina == pagina {
			t.Entradas[i].UltimoAcceso = time.Now() // Actualizar el tiempo de acceso
			return t.Entradas[i].Frame, TLBHit
		}
	}
	return 0, TLBMiss // No se encontró la entrada
}

// ============ LIMPIAR TLB ============ //

func (t *TLB) LimpiarTLB() {
	if !t.EstaHabilitada() {
		return // TLB deshabilitada, no hay nada que limpiar
	}
	t.Entradas = make([]EntradaTLB, 0, t.Capacidad)
}
