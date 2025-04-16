package paginacion

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"math"
	"net/http"
	"strconv"
)

// CrearTablasParaProceso asegura que se crea la tabla raíz.
// Las demás se crean on demand.
func CrearTablasParaProceso(pid uint) (idRaiz int, err error) {

	// Crear solo la tabla raíz
	tablaRaizID := crearTabla()

	// Registrar el proceso
	variables.Procesos[pid] = globals.Proceso{
		PID:         pid,
		TablaRaizID: tablaRaizID,
	}

	return tablaRaizID, nil
}

// crearTabla crea una tabla vacía sin entradas hijas (nivel intermedio o final).
func crearTabla() int {
	tablaID := variables.TablaIDCounter
	variables.TablaIDCounter++

	tabla := globals.TablaDePaginas{
		Entradas: make([]globals.EntradaTabla, variables.MemoryConfig.EntriesPerPage),
	}

	// Todas las entradas están vacías, se llenan on demand si hace falta
	variables.Tablas[tablaID] = tabla
	return tablaID
}

func HandleObtenerTabla(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	idTablaActualStr := query.Get("IDTablaActual")
	entradaStr := query.Get("entrada")

	idTablaActual, err := strconv.Atoi(idTablaActualStr)
	if err != nil {
		http.Error(w, "idTablaActual inválido", http.StatusBadRequest)
		return
	}

	entrada, err := strconv.Atoi(entradaStr)
	if err != nil {
		http.Error(w, "entrada inválida", http.StatusBadRequest)
		return
	}

	idHija, err := ObtenerTabla(idTablaActual, entrada)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]int{"tablaHijaID": idHija})
}

// ObtenerTabla Funcion para crear tablas hijas on demand (no estoy seguro si es asi)
func ObtenerTabla(idTablaActual int, entrada int) (int, error) {
	tabla, existe := variables.Tablas[idTablaActual]
	if !existe {
		return -1, fmt.Errorf("tabla %d no encontrada", idTablaActual)
	}

	entradaActual := &tabla.Entradas[entrada]

	// Si no tiene tabla hija, la creamos
	if entradaActual.TablaHija == -1 {
		idNueva := crearTabla()
		entradaActual.TablaHija = idNueva
		variables.Tablas[idTablaActual] = tabla // Guardar cambios
	}

	return entradaActual.TablaHija, nil
}

// ResolverDireccionFisica Traduce una dirección lógica a una dirección física
func ResolverDireccionFisica(pid uint, direccionLogica uint) (direccionFisica uint, err error) {
	proceso, ok := variables.Procesos[pid]
	if !ok {
		return 0, fmt.Errorf("proceso %d no encontrado", pid)
	}

	tablaActualID := proceso.TablaRaizID
	tablaActual := variables.Tablas[tablaActualID]

	indices, offset := TraducirDireccionLogica(direccionLogica)
	paginaSize := variables.MemoryConfig.PageSize

	for nivel, indice := range indices {
		if indice >= len(tablaActual.Entradas) {
			return 0, fmt.Errorf("índice fuera de rango en nivel %d", nivel)
		}

		entrada := tablaActual.Entradas[indice]

		if !entrada.Presente {
			return 0, fmt.Errorf("la entrada de la tabla no está presente para PID: %d, nivel: %d", pid, nivel)
		}

		if nivel < variables.MemoryConfig.NumberOfLevels-1 {
			tablaActualID = entrada.TablaHija
			tablaActual = variables.Tablas[tablaActualID]
		} else {
			direccionFisica = uint(entrada.Frame)*uint(paginaSize) + offset
		}
	}

	return direccionFisica, nil
}

// TraducirDireccionLogica Traduce una dirección lógica en los índices por nivel y el offset dentro de la página
func TraducirDireccionLogica(direccionLogica uint) (indices []int, offset uint) {
	bitsPorNivel := uint(math.Log2(float64(variables.MemoryConfig.EntriesPerPage)))
	cantNiveles := variables.MemoryConfig.NumberOfLevels
	offsetBits := uint(math.Log2(float64(variables.MemoryConfig.PageSize)))

	offset = direccionLogica & ((1 << offsetBits) - 1) // máscara de bits del offset
	indices = make([]int, cantNiveles)

	for i := 0; i < cantNiveles; i++ {
		shift := offsetBits + bitsPorNivel*uint(cantNiveles-1-i)
		mask := uint((1 << bitsPorNivel) - 1)
		indices[i] = int((direccionLogica >> shift) & mask)
	}

	return indices, offset
}
