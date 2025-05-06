package funciones

import (
	"fmt"
	"math"

	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

// CrearTablasParaProceso crea la tabla raíz para un nuevo proceso.
// Las tablas hijas se crean a demanda.
func CrearTablasParaProceso(pid uint) (tablaID int, err error) {
	tablaID = CrearTabla()

	variables.Procesos[pid] = globals.Proceso{
		PID:         pid,
		TablaRaizID: tablaID,
	}

	return tablaID, nil
}

// CrearTabla crea una nueva tabla de páginas vacía.
func CrearTabla() int {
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

	tablaID := variables.TablaIDCounter
	variables.Tablas[tablaID] = tabla
	variables.TablaIDCounter++

	return tablaID
}

// ResolverDireccionFisica traduce una dirección lógica en una dirección física real.
func ResolverDireccionFisica(pid uint, direccionLogica uint) (uint, error) {
	proceso, ok := variables.Procesos[pid]
	if !ok {
		return 0, fmt.Errorf("proceso %d no encontrado", pid)
	}

	tablaActual := variables.Tablas[proceso.TablaRaizID]
	indices, desplazamiento := TraducirDireccionLogica(direccionLogica)
	tamanioPagina := variables.MemoryConfig.PageSize

	for nivel, indice := range indices {
		if indice >= len(tablaActual.Entradas) {
			return 0, fmt.Errorf("índice fuera de rango en nivel %d", nivel)
		}

		entrada := tablaActual.Entradas[indice]

		// Si no está presente, puede implicar un page fault o asignación
		if !entrada.Presente {
			if nivel < variables.MemoryConfig.NumberOfLevels-1 {
				nuevaTablaID := CrearTabla()
				entrada.SiguienteNivel = variables.Tablas[nuevaTablaID]
				entrada.Presente = true
			} else {
				// Último nivel: asignar marco si no hay
				marco, err := AsignarMarco()
				if err != nil {
					return 0, fmt.Errorf("no se pudo asignar marco: %v", err)
				}
				entrada.NumeroMarco = marco
				entrada.Presente = true
			}
		}

		if nivel < variables.MemoryConfig.NumberOfLevels-1 {
			tablaActual = entrada.SiguienteNivel
		} else {
			return uint(entrada.NumeroMarco)*uint(tamanioPagina) + desplazamiento, nil
		}
	}
	return 0, fmt.Errorf("falló la resolución de dirección")
}

func TraducirDireccionLogica(direccionLogica uint) (indices []int, desplazamiento uint) {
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

func ObtenerMarcoLibre() (int, error) {
	numMarcos := len(variables.BitMap)

	for i := 0; i < numMarcos; i++ {
		if !variables.BitMap[i] {
			variables.BitMap[i] = true
			return i, nil
		}
	}

	return -1, fmt.Errorf("no hay marcos libres")
}

func AsignarMarco() (int, error) {
	for i, ocupado := range variables.BitMap {
		if !ocupado {
			variables.BitMap[i] = true
			return i, nil
		}
	}
	return -1, fmt.Errorf("no hay marcos libres disponibles")
}

func LiberarMarco(nroMarco int) {
	if nroMarco >= 0 && nroMarco < len(variables.BitMap) {
		variables.BitMap[nroMarco] = false
	}
}
