package handlers

import (
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/syscalls"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func HandlerDumpMemory(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	pidStr := query.Get("PID")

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

	syscalls.DumpMemory(*proceso)
}
