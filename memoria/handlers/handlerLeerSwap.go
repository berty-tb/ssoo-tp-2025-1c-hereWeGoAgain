package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"strconv"
)

func HandlerLeerSwap(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	pidStr := query.Get("PID")
	npaginaStr := query.Get("pagina")

	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	npagina, err := strconv.Atoi(npaginaStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Número de página inválido")
		return
	}

	swap, err := funciones.LeerPaginaDeSwap(uint(pid), uint(npagina))
	if err != nil {
		return
	}

	fmt.Println("swap: ", swap)

	jsonR.RespondWithJSON(w, http.StatusOK, swap)
}
