package handlers

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/syscalls"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

// Handler para manejar la petición de un DUMP_MEMORY proveniente de CPU
func HandlerDumpMemory(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	pidStr := query.Get("PID")

	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	pcb, ok := variables.PCBAsociados[uint(pid)]
	if !ok {
		jsonR.RespondWithError(w, http.StatusBadRequest, "El proceso no existe")
		return
	}

	log.Printf("Petición DUMP_MEMORY recibida, notificando a memoria...\n")
	syscalls.DumpMemory(*pcb)
	return
}
