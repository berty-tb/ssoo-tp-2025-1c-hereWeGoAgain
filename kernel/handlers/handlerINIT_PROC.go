package handlers

import (
	"github.com/sisoputnfrba/tp-golang/kernel/syscalls"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"strconv"
)

func HandlerinitProc(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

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

	syscalls.InitProc(archivoPseudocodigo, uint(tamanioProceso))

	jsonR.RespondWithJSON(w, http.StatusOK, "Proceso inicializado correctamente")
}
