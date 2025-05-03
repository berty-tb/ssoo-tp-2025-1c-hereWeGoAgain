package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"strconv"
)

func HandlerAccesoTabla(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	idTablaNivel1Str := query.Get("idTablaNivel1")
	direccionLogicaStr := query.Get("direccionLogica")

	idTablaNivel1, err := strconv.Atoi(idTablaNivel1Str)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "idTablaNivel1 inválido")
		return
	}

	direccionLogica, err := strconv.ParseUint(direccionLogicaStr, 10, 64)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "direccionLogica inválida")
		return
	}

	marco, err := AccederATablaPaginas(idTablaNivel1, uint(direccionLogica))
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]int{"marco": marco})
}

func AccederATablaPaginas(idTablaNivel1 int, direccionLogica uint) (int, error) {
	indices, _ := funciones.TraducirDireccionLogica(direccionLogica)

	tablaActual := variables.Tablas[idTablaNivel1]
	if tablaActual == nil {
		return -1, fmt.Errorf("tabla con ID %d no existe", idTablaNivel1)
	}

	for nivel, indice := range indices {
		if indice >= len(tablaActual.Entradas) {
			return -1, fmt.Errorf("índice fuera de rango en nivel %d", nivel)
		}

		entrada := tablaActual.Entradas[indice]

		if nivel < variables.MemoryConfig.NumberOfLevels-1 {
			if entrada.SiguienteNivel == nil {
				nuevaTablaID := funciones.CrearTabla()
				entrada.SiguienteNivel = variables.Tablas[nuevaTablaID]
				entrada.Presente = true
				return nuevaTablaID, nil
			}
			tablaActual = entrada.SiguienteNivel // bajás un nivel
		} else {
			if entrada.NumeroMarco == -1 {
				return -1, fmt.Errorf("el marco de memoria no está asignado")
			}
			return entrada.NumeroMarco, nil
		}
		fmt.Printf("Nivel actual: %v y Indice: %v\n", nivel, indice)
	}

	return -1, fmt.Errorf("no se pudo acceder a la tabla de páginas")
}
