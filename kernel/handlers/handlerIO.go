package handlers

import (
	"github.com/sisoputnfrba/tp-golang/kernel/syscalls"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"strconv"
)

func HandlerIO(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	io := query.Get("dispositivo")
	tiempoStr := query.Get("tiempo")
	pidStr := query.Get("PID")

	tiempo, err := strconv.Atoi(tiempoStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Tiempo inválido")
		return
	}

	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	proceso, ok := variables.PCBAsociados[uint(pid)]

	if !ok {
		jsonR.RespondWithError(w, http.StatusBadRequest, "El proceso no existe")
		return
	}

	_, ok = variables.IOmodules[io]

	if !ok {
		jsonR.RespondWithJSON(w, http.StatusBadRequest, "No se encuentra el dispositivo")
		return
	}

	syscalls.IO(io, uint(tiempo), proceso)
}
