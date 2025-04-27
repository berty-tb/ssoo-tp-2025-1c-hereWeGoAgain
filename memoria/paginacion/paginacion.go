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

// CrearTablasParaProceso crea la tabla raíz para un nuevo proceso.
// Las tablas hijas se crean a demanda.
func CrearTablasParaProceso(pid uint) (tablaRaiz *globals.TablaPagina, err error) {
	tablaRaiz = crearTabla()

	// Registrar el proceso en la tabla de procesos
	variables.Procesos[pid] = globals.Proceso{
		PID:         pid,
		TablaRaizID: *tablaRaiz,
	}

	return tablaRaiz, nil
}

// crearTabla crea una nueva tabla de páginas vacía.
func crearTabla() *globals.TablaPagina {
	tabla := &globals.TablaPagina{
		Entradas: make([]*globals.EntradaTablaPagina, variables.MemoryConfig.EntriesPerPage),
	}

	// Inicializar cada entrada como vacía
	for i := range tabla.Entradas {
		tabla.Entradas[i] = &globals.EntradaTablaPagina{
			Presente:       false,
			Modificado:     false,
			NumeroMarco:    -1, // -1 para indicar que aún no tiene frame asignado
			SiguienteNivel: nil,
		}
	}

	return tabla
}

// HandleObtenerTabla es el handler HTTP para obtener o crear una tabla hija.
func HandleObtenerTabla(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	idTablaActualStr := query.Get("idTablaActual")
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

	tablaActual := variables.Tablas[idTablaActual]
	idHija, err := ObtenerTablaHija(tablaActual, entrada)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]int{"idTablaHija": idHija})
}

// ObtenerTablaHija obtiene o crea una tabla hija de una entrada.
// Devuelve un identificador virtual (la dirección de la tabla hija casteada a int)
func ObtenerTablaHija(tablaActual *globals.TablaPagina, entrada int) (int, error) {
	if entrada < 0 || entrada >= len(tablaActual.Entradas) {
		return -1, fmt.Errorf("entrada fuera de rango")
	}

	entradaActual := tablaActual.Entradas[entrada]

	// Si no tiene hija, la creamos
	if entradaActual.SiguienteNivel == nil {
		entradaActual.SiguienteNivel = crearTabla()
	}

	// Retornamos un ID simulado usando la dirección de memoria de la tabla hija
	addrStr := fmt.Sprintf("%p", entradaActual.SiguienteNivel)[2:] // Sacamos el "0x"
	addr, err := strconv.ParseUint(addrStr, 16, 64)                // Parseamos como base 16
	if err != nil {
		// Manejar error
	}
	ptr := int(addr) // Ahora sí lo podés convertir a uintptr

	return ptr, nil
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

		// Si no estamos en el último nivel, bajar a la tabla hija
		if nivel < variables.MemoryConfig.NumberOfLevels-1 {
			if entrada.SiguienteNivel == nil {
				return 0, fmt.Errorf("tabla hija no existe en nivel %d", nivel)
			}
			tablaActual = *entrada.SiguienteNivel
		} else {
			// Último nivel: calcular dirección física
			direccionFisica = uint(entrada.NumeroMarco)*uint(tamanioPagina) + desplazamiento
		}
	}

	return direccionFisica, nil
}

// traducirDireccionLogica separa los bits en índices por nivel y offset final.
func traducirDireccionLogica(direccionLogica uint) (indices []int, desplazamiento uint) {
	bitsPorNivel := uint(math.Log2(float64(variables.MemoryConfig.EntriesPerPage)))
	cantidadNiveles := variables.MemoryConfig.NumberOfLevels
	bitsOffset := uint(math.Log2(float64(variables.MemoryConfig.PageSize)))

	desplazamiento = direccionLogica & ((1 << bitsOffset) - 1)
	indices = make([]int, cantidadNiveles)

	for i := 0; i < cantidadNiveles; i++ {
		shift := bitsOffset + bitsPorNivel*uint(cantidadNiveles-1-i)
		mask := uint((1 << bitsPorNivel) - 1)
		indices[i] = int((direccionLogica >> shift) & mask)
	}

	return indices, desplazamiento
}
