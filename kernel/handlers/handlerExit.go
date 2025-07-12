package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log/slog"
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

	variables.PCBmutex.Lock()
	procEjec := variables.PCBAsociados[PID]
	variables.PCBmutex.Unlock()

	cpuID, ok := funciones.ObtenerIDCPU(procEjec)
	if ok {
		variables.ProcEjecMutex.Lock()
		delete(variables.ProcesosEnEjecucion, cpuID)
		variables.ProcEjecMutex.Unlock()
	}

	slog.Info(fmt.Sprintf("## (%d) - Solicitó syscall: EXIT", PID))

	funciones.FinalizarProceso(PID)

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]any{
		"pid":    PID,
		"status": "proceso finalizado correctamente",
	})
}
