package tlb

import (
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

// ============ AGREGAR ENTRADA ============ //

func (t *TLB) AgregarEntrada(pagina, frame uint) {
	// Si la entrada ya existe (no se si hace falta, pero lo dejo por si acaso)
	for i, entrada := range t.Entradas {
		if entrada.Pagina == pagina {
			t.Entradas[i].UltimoAcceso = time.Now()
			return
		}
	}

	// Si la entrada no existe, se verifica la capacidad y se agrega la nueva entrada
	if len(t.Entradas) >= t.Capacidad {
		t.EliminarEntrada()
	}

	t.Entradas = append(t.Entradas, EntradaTLB{
		Pagina:       pagina,
		Frame:        frame,
		UltimoAcceso: time.Now(),
	})
}

func (t *TLB) EliminarEntrada() {
	switch t.Reemplazo {
	case "FIFO":
		t.Entradas = t.Entradas[1:] // eliminar el primero
	case "LRU":
		indiceMasViejo := 0
		masViejo := t.Entradas[0].UltimoAcceso
		for i, e := range t.Entradas { // buscar el que fue accedido hace más tiempo
			if e.UltimoAcceso.Before(masViejo) {
				indiceMasViejo = i
				masViejo = e.UltimoAcceso
			}
		}
		t.Entradas = slices.Delete(t.Entradas, indiceMasViejo, indiceMasViejo+1)
	}
}

// ============ BUSCAR ENTRADA ============ //

func (t *TLB) BuscarEntrada(pagina uint) (uint, RespuestaTLB) {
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
	t.Entradas = make([]EntradaTLB, 0, t.Capacidad)
}
