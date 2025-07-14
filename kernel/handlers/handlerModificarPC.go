package handlers

import (
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log/slog"
	"net/http"
	"strconv"
)

func HandlerModificarPC(w http.ResponseWriter, r *http.Request) {
	Query := r.URL.Query()
	PID := Query.Get("PID")
	Valor := Query.Get("Valor")

	if PID == "" || Valor == "" {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Missing PID or Valor parameter")
		return
	}

	pidUint, err := strconv.ParseUint(PID, 10, 32)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Invalid PID parameter")
		return
	}

	valorUint, err := strconv.ParseUint(Valor, 10, 32)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Invalid Valor parameter")
		return
	}

	slog.Debug("quiero pcb mutex")
	variables.PCBmutex.Lock()
	slog.Debug("tomo pcb mutex")
	PCBAsociado := variables.PCBAsociados[uint(pidUint)]
	variables.PCBmutex.Unlock()
	slog.Debug("libero pcb mutex")
	if PCBAsociado == nil {
		jsonR.RespondWithError(w, http.StatusNotFound, "PCB not found")
		return
	}

	PCBAsociado.PC = uint(valorUint)

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"message": "PC modified successfully"})
}
