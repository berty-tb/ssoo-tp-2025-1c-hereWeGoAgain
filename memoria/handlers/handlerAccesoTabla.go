package handlers

import (
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"strconv"
)

func HandlerAccesoTabla(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	PIDstr := query.Get("PID")
	direccionLogicaStr := query.Get("direccionLogica")

	direccionLogica, err := strconv.ParseUint(direccionLogicaStr, 10, 64)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "direccionLogica inválida")
		return
	}

	PID, err := strconv.ParseUint(PIDstr, 10, 64)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	marco, err := funciones.AccesoTablaPaginas(uint(PID), uint(direccionLogica))
	if err != nil {
		jsonR.RespondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]int{"marco": marco})
}
