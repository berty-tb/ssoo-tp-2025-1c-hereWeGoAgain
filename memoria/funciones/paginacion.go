package funciones

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"math"
	"unsafe"
)

// CrearTablasParaProceso crea la tabla raíz para un nuevo proceso.
// Las tablas hijas se crean a demanda.
func CrearTablasParaProceso(pid uint) (tablaRaiz *globals.TablaPagina, err error) {
	tablaRaiz = CrearTabla()

	variables.Procesos[pid] = globals.Proceso{
		PID:         pid,
		TablaRaizID: tablaRaiz,
	}

	return tablaRaiz, nil
}

// CrearTabla crea una nueva tabla de páginas vacía.
func CrearTabla() *globals.TablaPagina {
	tabla := &globals.TablaPagina{
		Entradas: make([]*globals.EntradaTablaPagina, variables.MemoryConfig.EntriesPerPage),
	}

	for i := range tabla.Entradas {
		tabla.Entradas[i] = &globals.EntradaTablaPagina{
			Presente:       false,
			Modificado:     false,
			NumeroMarco:    -1,
			SiguienteNivel: nil,
		}
	}
	return tabla
}

// ResolverDireccionFisica traduce una dirección lógica en una dirección física real.
func ResolverDireccionFisica(pid uint, direccionLogica uint) (direccionFisica uint, err error) {
	proceso, ok := variables.Procesos[pid]
	if !ok {
		return 0, fmt.Errorf("proceso %d no encontrado", pid)
	}

	tablaActual := proceso.TablaRaizID

	indices, desplazamiento := traducirDireccionLogica(direccionLogica)
	tamanioPagina := variables.MemoryConfig.PageSize

	for nivel, indice := range indices {
		if indice >= len(tablaActual.Entradas) {
			return 0, fmt.Errorf("índice fuera de rango en nivel %d", nivel)
		}

		entrada := tablaActual.Entradas[indice]

		if !entrada.Presente {
			return 0, fmt.Errorf("página no presente: PID %d, nivel %d", pid, nivel)
		}
		if nivel < variables.MemoryConfig.NumberOfLevels-1 {
			if entrada.SiguienteNivel == nil {
				return 0, fmt.Errorf("tabla hija no existe en nivel %d", nivel)
			}
			tablaActual = entrada.SiguienteNivel
		} else {
			direccionFisica = uint(entrada.NumeroMarco)*uint(tamanioPagina) + desplazamiento
		}
	}
	return direccionFisica, nil
}

func traducirDireccionLogica(direccionLogica uint) (indices []int, desplazamiento uint) {
	tamanioPagina := variables.MemoryConfig.PageSize
	entradasPorTabla := variables.MemoryConfig.EntriesPerPage
	cantidadNiveles := variables.MemoryConfig.NumberOfLevels

	desplazamiento = direccionLogica % uint(tamanioPagina)
	nroPagina := direccionLogica / uint(tamanioPagina)

	indices = make([]int, cantidadNiveles)

	for x := 0; x < cantidadNiveles; x++ {
		exp := cantidadNiveles - (x + 1)
		divisor := uint(math.Pow(float64(entradasPorTabla), float64(exp)))
		indices[x] = int(nroPagina/divisor) % entradasPorTabla
	}

	return indices, desplazamiento
}

func HayMemoriaParaProceso(tamanioProceso uint) bool {
	// Mock: siempre hay memoria
	return true
}

func ObtenerIdentificadorTabla(tabla *globals.TablaPagina) uint {
	// Mock: usamos la dirección de memoria como identificador
	return uint(uintptr(unsafe.Pointer(tabla)))
}
