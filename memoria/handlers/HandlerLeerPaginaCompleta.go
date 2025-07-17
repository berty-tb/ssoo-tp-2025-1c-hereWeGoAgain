package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func HandlerLeerPaginaCompleta(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	PIDstr := query.Get("PID")
	dirFisicaStr := query.Get("direccionFisica")

	PID, err := strconv.Atoi(PIDstr)

	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	variables.ProcesosMutex.RLock()
	proceso, exits := variables.Procesos[uint(PID)]
	variables.ProcesosMutex.RUnlock()

	if !exits {
		jsonR.RespondWithError(w, http.StatusBadRequest, "No hay proceso asociado al PID")
		return
	}

	variables.ProcesosMutex.RLock()
	_, ok := variables.Procesos[uint(PID)]
	variables.ProcesosMutex.RUnlock()
	if !ok {
		jsonR.RespondWithError(w, http.StatusBadRequest, "No hay proceso asociado al PID")
		return
	}

	dirFisica, err := strconv.Atoi(dirFisicaStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Dirección física inválida")
		return
	}

	time.Sleep(time.Duration(variables.MemoryConfig.MemoryDelay) * time.Millisecond)

	tamPagina := variables.MemoryConfig.PageSize

	if dirFisica%tamPagina != 0 {
		jsonR.RespondWithError(w, http.StatusBadRequest, "La dirección no corresponde al inicio de una página")
		return
	}

	variables.UserMemoryMutex.Lock()
	mem := variables.UserMemory.Memory
	variables.UserMemoryMutex.Unlock()

	if dirFisica+tamPagina > len(mem) {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Lectura fuera del rango de memoria")
		return
	}

	variables.UserMemoryMutex.Lock()
	pagina := mem[dirFisica : dirFisica+tamPagina]
	slog.Info(fmt.Sprintf("##PID: %d - Lectura - Dir. Física: %d - Tamaño: %d", PID, dirFisica, len(pagina)))
	variables.UserMemoryMutex.Unlock()

	variables.ProcesosMutex.Lock()
	proceso.Metricas.MemoryReads++
	variables.ProcesosMutex.Unlock()

	variables.UserMemoryMutex.Lock()
	copiedPage := make([]byte, len(pagina))
	copy(copiedPage, pagina)
	variables.UserMemoryMutex.Unlock()
	
	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)
	w.Write(copiedPage)
}
