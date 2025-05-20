package handlers

import (
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"strconv"
)

func HandlerExit(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	pidStr := query.Get("PID")

	if pidStr == "" {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID no proporcionado")
		return
	}

	PID, err := strconv.Atoi(pidStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	funciones.FinalizarProceso(uint(PID))

	jsonR.RespondWithJSON(w, http.StatusOK, PID)
}
