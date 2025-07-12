package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/syscalls"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log/slog"
	"net/http"
	"strconv"
)

func HandlerinitProc(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	pid := query.Get("PID")
	archivoPseudocodigo := query.Get("archivo")
	tamanioProcesoStr := query.Get("tamanio")
	tamanioProceso, err := strconv.Atoi(tamanioProcesoStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Tamaño de proceso inválido")
		return
	}

	if archivoPseudocodigo == "" {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Archivo de pseudocódigo inválido")
		return
	}

	pidInt, err := strconv.Atoi(pid)

	if pid == "" {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID no proporcionado")
		return
	}

	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido (no es un número entero)")
		return
	}

	slog.Info(fmt.Sprintf("## (%d) - Solicitó syscall: INIT_PROC", pidInt))

	syscalls.InitProc(archivoPseudocodigo, uint(tamanioProceso))

	jsonR.RespondWithJSON(w, http.StatusOK, "Proceso inicializado correctamente")
}
