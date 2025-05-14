package funciones

import (
	"fmt"
	"log"
	"math"

	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

// CrearTablasParaProceso crea una nueva tabla de páginas vacía.
func CrearTablasParaProceso(pid uint) error {
	tablaRaiz := CrearTabla() // Crea una tabla vacía

	variables.Procesos[pid] = &globals.Proceso{
		PID:       pid,
		TablaRaiz: tablaRaiz,
		Metricas:  globals.ProcessMetrics{},
	}

	return nil
}

// CrearTabla Crea una tabla vacía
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
func ResolverDireccionFisica(pid uint, direccionLogica uint) (uint, error) {
	proceso, ok := variables.Procesos[pid]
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
	log.Printf("Dirección lógica: %d -> Indices: %v, Desplazamiento: %d", direccionLogica, indices, desplazamiento)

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

func LiberarTablaPaginas(tabla *globals.TablaPagina) {
	for _, entrada := range tabla.Entradas {
		if entrada.Presente {
			if entrada.SiguienteNivel != nil {
				LiberarTablaPaginas(entrada.SiguienteNivel)
			} else {
				LiberarMarco(entrada.NumeroMarco)
			}
			entrada.Presente = false
		}
	}
}

func LiberarMarco(nroMarco int) {
	if nroMarco >= 0 && nroMarco < len(variables.BitMap) {
		variables.BitMap[nroMarco] = false
	}
}

func SuspenderPagina(pid uint, nroPagina uint, entrada *globals.EntradaTablaPagina) error {
	pageSize := variables.MemoryConfig.PageSize
	marco := entrada.NumeroMarco
	inicio := marco * pageSize
	fin := inicio + pageSize

	if inicio >= len(variables.UserMemory.Memory) || fin > len(variables.UserMemory.Memory) {
		return fmt.Errorf("marco %d fuera de rango", marco)
	}

	contenido := make([]byte, pageSize)
	copy(contenido, variables.UserMemory.Memory[inicio:fin])

	err := EscribirPaginaASwap(pid, nroPagina, contenido)
	if err != nil {
		return fmt.Errorf("error escribiendo página %d en SWAP: %v", nroPagina, err)
	}

	LiberarMarco(marco)
	entrada.Presente = false
	entrada.NumeroMarco = -1

	return nil
}

func CalcularNroPagina(indices []int, entradasPorNivel int) int {
	total := 0
	niveles := len(indices)

	for i, val := range indices {
		exp := niveles - (i + 1)
		total += val * int(math.Pow(float64(entradasPorNivel), float64(exp)))
	}

	return total
}

func RecorrerYSuspenderPaginas(pid uint, tabla *globals.TablaPagina, nivel int, indices []int) error {
	for i, entrada := range tabla.Entradas {
		if nivel < variables.MemoryConfig.NumberOfLevels-1 {
			if entrada.SiguienteNivel != nil {
				err := RecorrerYSuspenderPaginas(pid, entrada.SiguienteNivel, nivel+1, append(indices, i))
				if err != nil {
					return err
				}
			}
		} else {
			if entrada.Presente {
				nroPagina := CalcularNroPagina(append(indices, i), variables.MemoryConfig.EntriesPerPage)
				fmt.Println(nroPagina)
				err := SuspenderPagina(pid, uint(nroPagina), entrada)
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func ObtenerMarcosDesdeTabla(tabla *globals.TablaPagina) []int {
	var marcos []int
	recorrerTablaRecursivamente(tabla, &marcos)
	return marcos
}

func recorrerTablaRecursivamente(tabla *globals.TablaPagina, marcos *[]int) {
	for _, entrada := range tabla.Entradas {
		if entrada.Presente {
			if entrada.SiguienteNivel != nil {
				recorrerTablaRecursivamente(entrada.SiguienteNivel, marcos)
			} else {
				*marcos = append(*marcos, entrada.NumeroMarco)
			}
		}
	}
}
