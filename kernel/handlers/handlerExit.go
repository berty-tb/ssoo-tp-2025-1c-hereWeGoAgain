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

	slog.Debug("quiero pcb mutex")
	variables.PCBmutex.Lock()
	slog.Debug("tomo pcb mutex")
	procEjec := variables.PCBAsociados[PID]
	variables.PCBmutex.Unlock()
	slog.Debug("libero pcb mutex")

	cpuID, ok := funciones.ObtenerIDCPU(procEjec)
	if ok {
		slog.Debug("quiero procEjec mutex")
		variables.ProcEjecMutex.Lock()
		slog.Debug("tomo procEjec mutex")
		delete(variables.ProcesosEnEjecucion, cpuID)
		variables.ProcEjecMutex.Unlock()
		slog.Debug("libero procEjec mutex")
	}

	slog.Info(fmt.Sprintf("## (%d) - Solicitó syscall: EXIT", PID))

	funciones.FinalizarProceso(PID)

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]any{
		"pid":    PID,
		"status": "proceso finalizado correctamente",
	})
}
