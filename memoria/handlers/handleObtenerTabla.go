package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"strconv"
)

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
		entradaActual.SiguienteNivel = funciones.CrearTabla()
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
