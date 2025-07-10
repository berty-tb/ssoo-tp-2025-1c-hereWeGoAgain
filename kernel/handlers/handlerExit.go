package handlers

import (
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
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

	pidInt, err := strconv.ParseUint(pidStr, 10, 32)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido (no es uint válido)")
		return
	}
	PID := uint(pidInt)

	log.Printf("Recibida syscall EXIT para PID: %d", PID)
	
	funciones.FinalizarProceso(PID)

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]any{
		"pid":    PID,
		"status": "proceso finalizado correctamente",
	})
}
