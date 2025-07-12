package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log/slog"
	"net/http"
	"strconv"
)

func HandlerFinalizarProceso(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	PIDstr := query.Get("PID")
	pid, err := strconv.Atoi(PIDstr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	variables.ProcesosMutex.RLock()
	proceso, ok := variables.Procesos[uint(pid)]
	variables.ProcesosMutex.RUnlock()
	if !ok {
		jsonR.RespondWithError(w, http.StatusBadRequest, "No hay proceso asociado al PID")
		return
	}

	funciones.LiberarTablaPaginas(proceso.TablaRaiz)

	if _, ok := variables.SwapTable[uint(pid)]; ok {
		delete(variables.SwapTable, uint(pid))
	}

	slog.Info(fmt.Sprintf("## PID: %d - Proceso Destruido - Métricas - Acc.T.Pag: %d; Inst.Sol.: %d; SWAP: %d; Mem.Prin.: %d; Lec.Mem.: %d; Esc.Mem.: %d",
		pid,
		proceso.Metricas.AccessToPageTables,
		proceso.Metricas.InstructionsSent,
		proceso.Metricas.SwapOperations,
		proceso.Metricas.UserMemoryUploads,
		proceso.Metricas.MemoryReads,
		proceso.Metricas.MemoryWrites,
	))

	variables.ProcesosMutex.Lock()
	delete(variables.Procesos, uint(pid))
	variables.ProcesosMutex.Unlock()

	jsonR.RespondWithJSON(w, http.StatusOK, "Proceso finalizado correctamente")
}
