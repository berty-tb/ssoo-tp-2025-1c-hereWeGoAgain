package funciones

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"math"
	"time"
)

func CrearTablasParaProceso(pid uint) error {
	tablaRaiz := CrearTabla()

	variables.ProcesosMutex.Lock()
	variables.Procesos[pid] = &globals.Proceso{
		PID:       pid,
		TablaRaiz: tablaRaiz,
		Metricas:  globals.ProcessMetrics{},
	}
	variables.ProcesosMutex.Unlock()
	return nil
}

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

func ObtenerOCrearEntradaTabla(tablaRaiz *globals.TablaPagina, indices []int, entradasPorNivel int) *globals.EntradaTablaPagina {
	tabla := tablaRaiz
	for i := 0; i < len(indices)-1; i++ {
		idx := indices[i]
		if tabla.Entradas[idx] == nil {
			tabla.Entradas[idx] = &globals.EntradaTablaPagina{
				SiguienteNivel: &globals.TablaPagina{
					Entradas: make([]*globals.EntradaTablaPagina, entradasPorNivel),
				},
			}
		}
		if tabla.Entradas[idx].SiguienteNivel == nil {
			tabla.Entradas[idx].SiguienteNivel = &globals.TablaPagina{
				Entradas: make([]*globals.EntradaTablaPagina, entradasPorNivel),
			}
		}
		tabla = tabla.Entradas[idx].SiguienteNivel
	}
	hojaIdx := indices[len(indices)-1]
	if tabla.Entradas[hojaIdx] == nil {
		tabla.Entradas[hojaIdx] = &globals.EntradaTablaPagina{}
	}
	return tabla.Entradas[hojaIdx]
}

func LiberarTablaPaginas(tabla *globals.TablaPagina) {
	for _, entrada := range tabla.Entradas {
		if entrada == nil {
			continue
		}
		if entrada.Presente {
			if entrada.SiguienteNivel != nil {
				LiberarTablaPaginas(entrada.SiguienteNivel)
			} else {
				if entrada.NumeroMarco >= 0 {
					LiberarMarco(entrada.NumeroMarco)
				}
				entrada.NumeroMarco = -1
			}
			entrada.Presente = false
		}
	}
}
func ObtenerMarcosDesdeTabla(tabla *globals.TablaPagina) []int {
	var marcos []int
	time.Sleep(time.Duration(variables.MemoryConfig.MemoryDelay) * time.Millisecond)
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

func AsignarMarco() (int, error) {
	variables.FramesOcupadosMutex.Lock()
	defer variables.FramesOcupadosMutex.Unlock()
	for i, ocupado := range variables.BitMap {
		if !ocupado {
			variables.BitMap[i] = true
			return i, nil
		}
	}
	return -1, fmt.Errorf("no hay marcos libres disponibles")
}

func LiberarMarco(nroMarco int) {
	variables.FramesOcupadosMutex.Lock()
	defer variables.FramesOcupadosMutex.Unlock()
	if nroMarco >= 0 && nroMarco < len(variables.BitMap) {
		variables.BitMap[nroMarco] = false
	}
}

func HayMarcosLibres(n int) bool {
	libres := 0
	variables.FramesOcupadosMutex.RLock()
	defer variables.FramesOcupadosMutex.RUnlock()
	for _, ocupado := range variables.BitMap {
		if !ocupado {
			libres++
			if libres >= n {
				return true
			}
		}
	}
	return false
}

func SuspenderPagina(pid uint, nroPagina uint, entrada *globals.EntradaTablaPagina) error {
	if entrada == nil || !entrada.Presente {
		return nil
	}
	pageSize := variables.MemoryConfig.PageSize
	marco := entrada.NumeroMarco
	inicio := marco * pageSize
	fin := inicio + pageSize

	variables.UserMemoryMutex.Lock()
	lenMemory := len(variables.UserMemory.Memory)
	variables.UserMemoryMutex.Unlock()

	if inicio >= lenMemory || fin > lenMemory {
		return fmt.Errorf("marco %d fuera de rango", marco)
	}

	contenido := make([]byte, pageSize)
	variables.UserMemoryMutex.Lock()
	copy(contenido, variables.UserMemory.Memory[inicio:fin])
	variables.UserMemoryMutex.Unlock()
	err := EscribirPaginaASwap(pid, nroPagina, contenido)
	if err != nil {
		return fmt.Errorf("error escribiendo página %d en SWAP: %v", nroPagina, err)
	}

	LiberarMarco(marco)
	entrada.Presente = false
	entrada.NumeroMarco = -1
	entrada.Modificado = false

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
		if entrada == nil {
			continue
		}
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
				err := SuspenderPagina(pid, uint(nroPagina), entrada)
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}
