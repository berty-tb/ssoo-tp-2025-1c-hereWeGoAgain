package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

func HandlerActualizarPagina(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	PIDstr := query.Get("PID")
	direccionStr := query.Get("direccionFisica")

	PIDu64, err := strconv.ParseUint(PIDstr, 10, 32)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}
	PID := uint(PIDu64)

	variables.ProcesosMutex.RLock()
	proceso, ok := variables.Procesos[PID]
	variables.ProcesosMutex.RUnlock()

	if !ok {
		jsonR.RespondWithError(w, http.StatusBadRequest, "No hay proceso asociado al PID")
		return
	}

	dirFisica, err := strconv.ParseUint(direccionStr, 10, 32)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Dirección física inválida")
		return
	}
	direccionFisica := uint(dirFisica)

	tamanioPagina := variables.MemoryConfig.PageSize
	if direccionFisica%uint(tamanioPagina) != 0 {
		jsonR.RespondWithError(w, http.StatusBadRequest, "La dirección física no está alineada al inicio de una página")
		return
	}

	body, err := io.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "Error al leer el cuerpo de la solicitud")
		return
	}

	if len(body) != tamanioPagina {
		jsonR.RespondWithError(w, http.StatusBadRequest, fmt.Sprintf("Se esperaban %d bytes, pero se recibieron %s", tamanioPagina, string(body)))
		return
	}

	variables.UserMemoryMutex.Lock()
	lenMemoria := len(variables.UserMemory.Memory)
	variables.UserMemoryMutex.Unlock()

	if direccionFisica+uint(tamanioPagina) > uint(lenMemoria) {
		jsonR.RespondWithError(w, http.StatusBadRequest, "La escritura excede el tamaño de la memoria")
		return
	}

	time.Sleep(time.Duration(variables.MemoryConfig.MemoryDelay) * time.Millisecond)

	variables.UserMemoryMutex.Lock()
	copy(variables.UserMemory.Memory[direccionFisica:], body)
	variables.UserMemoryMutex.Unlock()

	variables.ProcesosMutex.Lock()
	proceso.Metricas.MemoryWrites++
	variables.ProcesosMutex.Unlock()

	slog.Info(fmt.Sprintf("##PID: %d - Escritura página - Dir. Física: %d - Tamaño: %d", PID, direccionFisica, len(body)))

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"estado": "OK"})
}
