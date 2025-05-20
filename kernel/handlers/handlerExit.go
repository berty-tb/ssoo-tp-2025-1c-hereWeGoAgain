package handlers

import (
	"net/http"
	"strconv"
)

func HandlerExit(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	pidStr := query.Get("PID")

	if pidStr == "" {
		http.Error(w, "PID no proporcionado", http.StatusBadRequest)
		return
	}

	PID, err := strconv.Atoi(pidStr)
	if err != nil {
		http.Error(w, "PID inválido", http.StatusBadRequest)
		return
	}

	funciones.


}

