package funciones

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"log/slog"
	"math"
	"os"
)

func ObtenerMarco(pid uint, direccionLogica uint) (uint, error) {
	variables.ProcesosMutex.RLock()
	proceso, ok := variables.Procesos[pid]
	variables.ProcesosMutex.RUnlock()
	if !ok {
		return 0, fmt.Errorf("proceso %d no encontrado", pid)
	}

	proceso.TablaRaiz.Mutex.Lock()
	defer proceso.TablaRaiz.Mutex.Unlock()

	tablaActual := proceso.TablaRaiz
	indices, _ := TraducirDireccionLogica(direccionLogica)

	for nivel, indice := range indices {
		if indice >= len(tablaActual.Entradas) {
			return 0, fmt.Errorf("índice fuera de rango en nivel %d", nivel)
		}

		entrada := tablaActual.Entradas[indice]
		if entrada == nil {
			return 0, fmt.Errorf("entrada de tabla no inicializada en nivel %d", nivel)
		}

		if !entrada.Presente {
			return 0, fmt.Errorf("página no presente en memoria en nivel %d", nivel)
		}

		if nivel < variables.MemoryConfig.NumberOfLevels-1 {
			tablaActual = entrada.SiguienteNivel
		} else {
			slog.Info(fmt.Sprintf("(%d) FRAME: %d", pid, entrada.NumeroMarco))
			return uint(entrada.NumeroMarco), nil
		}
	}

	os.Exit(1)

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
