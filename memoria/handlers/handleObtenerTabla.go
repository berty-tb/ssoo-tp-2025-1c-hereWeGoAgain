package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
)

func HandleObtenerTabla(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	idTablaActualStr := query.Get("idTablaActual")

	fmt.Println(idTablaActualStr)
	jsonR.RespondWithJSON(w, http.StatusOK, "success")
	return
}

/*



import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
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
		jsonR.RespondWithError(w, http.StatusBadRequest, "idTablaActual inválido")
		return
	}

	entrada, err := strconv.Atoi(entradaStr)
	if err != nil || entrada > variables.MemoryConfig.EntriesPerPage-1 {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Entrada de pagina invalida.")
		return
	}

	idHija, err := ObtenerTablaHija(idTablaActual, entrada)

	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]int{"idTablaHija": idHija})
}

// ObtenerTablaHija obtiene o crea una tabla hija de una entrada.
func ObtenerTablaHija(idTablaActual, entrada int) (int, error) {
	tablaActual, ok := variables.Tablas[uint(idTablaActual)]
	if !ok {
		return -1, fmt.Errorf("tabla con ID %d no encontrada", idTablaActual)
	}

	if entrada < 0 || entrada >= len(tablaActual.Entradas) {
		return -1, fmt.Errorf("entrada fuera de rango")
	}

	entradaActual := tablaActual.Entradas[entrada]

	if entradaActual.SiguienteNivel == nil {
		idHija := variables.TablaIDCounter
		nuevaTabla := funciones.CrearTabla()

		entradaActual.SiguienteNivel = nuevaTabla // Corregir acceso a la nueva tabla con puntero
		return idHija, nil
	}

	for id, tabla := range variables.Tablas {
		if tabla == entradaActual.SiguienteNivel {
			return int(id), nil
		}
	}

	return -1, fmt.Errorf("no se encontró el ID de la tabla hija existente")
}

*/
