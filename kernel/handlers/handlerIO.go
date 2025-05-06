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
	pcStr := query.Get("PC")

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

	pc, err := strconv.Atoi(pcStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PC inválido")
		return
	}

	proceso := variables.PCBAsociados[uint(pid)]

	proceso.PC = uint(pc)

	syscalls.IO(io, uint(tiempo), proceso)
}
