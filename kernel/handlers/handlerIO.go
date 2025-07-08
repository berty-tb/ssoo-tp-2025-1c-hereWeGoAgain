package handlers

import (
	"github.com/sisoputnfrba/tp-golang/kernel/syscalls"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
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
		log.Printf("Error: solicitud IO sin parámetro 'dispositivo'")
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
		log.Printf("Error al convertir PID: %s", err.Error())
		return
	}

	variables.PCBmutex.Lock()
	proceso, ok := variables.PCBAsociados[uint(pid)]
	variables.PCBmutex.Unlock()
	if !ok {
		jsonR.RespondWithError(w, http.StatusBadRequest, "El proceso no existe")
		log.Printf("Error: solicitud IO para un proceso inexistente con PID %d", pid)
		return
	}

	syscalls.IO(ioName, uint(tiempo), proceso)

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
