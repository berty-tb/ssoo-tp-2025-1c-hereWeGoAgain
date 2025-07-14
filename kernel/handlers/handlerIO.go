package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/syscalls"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log/slog"
	"net/http"
	"strconv"
)

func HandlerIO(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	ioName := query.Get("dispositivo")
	tiempoStr := query.Get("tiempo")
	pidStr := query.Get("PID")

	if ioName == "" {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Falta el parámetro 'dispositivo'")
		slog.Error(fmt.Sprintf("Error: solicitud IO sin parámetro 'dispositivo'"))
		return
	}

	tiempo, err := strconv.Atoi(tiempoStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Tiempo inválido")
		return
	}

	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		slog.Error(fmt.Sprintf("Error al convertir PID: %s", err.Error()))
		return
	}

	slog.Debug("quiero pcb mutex")
	variables.PCBmutex.Lock()
	slog.Debug("tomo pcb mutex")
	proceso, ok := variables.PCBAsociados[uint(pid)]
	variables.PCBmutex.Unlock()
	slog.Debug("libero pcb mutex")
	if !ok {
		jsonR.RespondWithError(w, http.StatusBadRequest, "El proceso no existe")
		slog.Error(fmt.Sprintf("Error: solicitud IO para un proceso inexistente con PID %d", pid))
		return
	}

	slog.Info(fmt.Sprintf("## (%d) - Solicitó syscall: IO", pid))

	syscalls.IO(ioName, uint(tiempo), proceso)

	slog.Info(fmt.Sprintf("## (%d) Bloqueado por IO: %s", pid, ioName))

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
