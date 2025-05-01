package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"strconv"
	"strings"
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

	ImprimirArbolTablas(idTablaActual, entrada)

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]int{"idTablaHija": idHija})
}

// ObtenerTablaHija obtiene o crea una tabla hija de una entrada.
// Devuelve un identificador virtual (la dirección de la tabla hija casteada a int)
func ObtenerTablaHija(idTablaActual, entrada int) (int, error) {
	tablaActual, ok := variables.Tablas[idTablaActual]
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

		entradaActual.SiguienteNivel = variables.Tablas[nuevaTabla]
		return idHija, nil
	}

	for id, tabla := range variables.Tablas {
		if tabla == entradaActual.SiguienteNivel {
			return id, nil
		}
	}

	return -1, fmt.Errorf("no se encontró el ID de la tabla hija existente")
}

func ImprimirArbolTablas(idTabla int, nivel int) {
	tabla := variables.Tablas[idTabla]
	if tabla == nil {
		return
	}

	indent := strings.Repeat("  ", nivel)
	fmt.Printf("%s📦 Tabla ID: %d\n", indent, idTabla)

	for i, entrada := range tabla.Entradas {
		if entrada.SiguienteNivel != nil {
			// Buscamos el ID de la tabla hija
			idHija := -1
			for id, t := range variables.Tablas {
				if t == entrada.SiguienteNivel {
					idHija = id
					break
				}
			}
			if idHija != -1 {
				fmt.Printf("%s  ↳ Entrada %d → Tabla Hija ID: %d\n", indent, i, idHija)
				ImprimirArbolTablas(idHija, nivel+1)
			}
		}
	}
}
