package tlb

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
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

// ============ LOGGING DEL ESTADO DE LA TLB ============ //
func (t *TLB) logTLB() {
	var contenido []string
	for i := 0; i < t.Capacidad; i++ {
		if i < len(t.Entradas) {
			contenido = append(contenido, fmt.Sprintf("Pag %d", t.Entradas[i].Pagina))
		} else {
			contenido = append(contenido, "-")
		}
	}
	log.Printf("TLB Actualizada: [ %s ]", strings.Join(contenido, " , "))
}

// ============ AGREGAR ENTRADA ============ //
func (t *TLB) AgregarEntrada(pagina, frame uint) {
	if !t.EstaHabilitada() {
		return
	}

	// Si la entrada ya existe, actualizá el acceso (evitás duplicar)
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
		indice := t.eliminarEntrada() // ahora devuelve el índice
		t.Entradas[indice] = nuevaEntrada
	}

	t.logTLB() // imprime la TLB completa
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

	paginaEliminada := t.Entradas[indiceEliminado].Pagina
	log.Printf("TLB Reemplazo - Entrada %d eliminada (Pagina %d) con el algoritmo %v", indiceEliminado, paginaEliminada, variables.CPUConfig.TlbReplacement)

	return indiceEliminado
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
