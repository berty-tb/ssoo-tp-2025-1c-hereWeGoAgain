package handlers

import (
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func HandlerResolverDireccionFisica(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	PIDstr := query.Get("PID")
	direccionStr := query.Get("direccionLogica")

	PID, err := strconv.Atoi(PIDstr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	direccionLogica, err := strconv.Atoi(direccionStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Dirección lógica inválida")
		return
	}

	direccionFisica, err := funciones.ResolverDireccionFisica(uint(PID), uint(direccionLogica))
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonR.RespondWithJSON(w, http.StatusOK, direccionFisica)
}
