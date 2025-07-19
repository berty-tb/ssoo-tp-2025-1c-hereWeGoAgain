package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

func HandlerSuspenderProceso(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	pidStr := query.Get("PID")

	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	time.Sleep(time.Duration(variables.MemoryConfig.SwapDelay) * time.Millisecond)
	err = SuspenderProceso(uint(pid))

	slog.Info(fmt.Sprintf("Se suspendio el proceso con PID: %d", pid))

	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	variables.ProcesosMutex.Lock()
	variables.Procesos[uint(pid)].Metricas.SwapOperations++
	variables.ProcesosMutex.Unlock()

	jsonR.RespondWithJSON(w, http.StatusOK, "Proceso suspendido correctamente")
}

func SuspenderProceso(pid uint) error {
	variables.ProcesosMutex.RLock()
	proceso, ok := variables.Procesos[pid]
	variables.ProcesosMutex.RUnlock()

	if !ok {
		return fmt.Errorf("proceso %d no encontrado", pid)
	}

	tablaRaiz := proceso.TablaRaiz

	return funciones.RecorrerYSuspenderPaginas(pid, tablaRaiz, 0, []int{})
}
