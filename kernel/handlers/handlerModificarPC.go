package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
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

	PCBAsociado := variables.PCBAsociados[uint(pidUint)]
	if PCBAsociado == nil {
		jsonR.RespondWithError(w, http.StatusNotFound, "PCB not found")
		return
	}

	PCBAsociado.PC = uint(valorUint)

	fmt.Print("soy caca dos")

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"message": "PC modified successfully"})
}
