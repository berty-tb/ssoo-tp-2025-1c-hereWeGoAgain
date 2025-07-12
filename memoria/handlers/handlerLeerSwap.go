package handlers

import (
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"strconv"
	"time"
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

	time.Sleep(time.Duration(variables.MemoryConfig.SwapDelay) * time.Millisecond)

	swap, err := funciones.LeerPaginaDeSwap(uint(pid), uint(npagina))
	if err != nil {
		return
	}

	variables.ProcesosMutex.Lock()
	variables.Procesos[uint(pid)].Metricas.SwapOperations++
	variables.ProcesosMutex.Unlock()

	jsonR.RespondWithJSON(w, http.StatusOK, swap)
}
