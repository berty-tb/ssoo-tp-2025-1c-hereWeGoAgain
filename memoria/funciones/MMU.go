package funciones

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"math"
)

func ResolverDireccionFisica(pid uint, direccionLogica uint) (uint, error) {
	variables.ProcesosMutex.RLock()
	proceso, ok := variables.Procesos[pid]
	variables.ProcesosMutex.RUnlock()
	if !ok {
		return 0, fmt.Errorf("proceso %d no encontrado", pid)
	}

	tablaActual := proceso.TablaRaiz
	indices, desplazamiento := TraducirDireccionLogica(direccionLogica)
	tamanioPagina := variables.MemoryConfig.PageSize

	for nivel, indice := range indices {
		if indice >= len(tablaActual.Entradas) {
			return 0, fmt.Errorf("índice fuera de rango en nivel %d", nivel)
		}

		entrada := tablaActual.Entradas[indice]

		if !entrada.Presente {
			if nivel < variables.MemoryConfig.NumberOfLevels-1 {
				nuevaTabla := CrearTabla()
				entrada.SiguienteNivel = nuevaTabla
				entrada.Presente = true
			} else {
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
