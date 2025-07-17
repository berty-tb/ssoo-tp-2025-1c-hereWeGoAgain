package handlers

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func HandlerEscrituraMemoria(w http.ResponseWriter, r *http.Request) {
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
	proceso, exits := variables.Procesos[PID]
	variables.ProcesosMutex.RUnlock()

	if !exits {
		jsonR.RespondWithError(w, http.StatusBadRequest, "No hay proceso asociado al PID")
		return
	}

	direccionFisica, err := strconv.Atoi(direccionStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Dirección física inválida")
		return
	}

	valores, err := io.ReadAll(r.Body)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "No se pudo leer el cuerpo del request")
		return
	}
	defer r.Body.Close()

	if len(valores) == 0 {
		jsonR.RespondWithError(w, http.StatusBadRequest, "No se recibió ningún valor para escribir")
		return
	}

	variables.UserMemoryMutex.Lock()
	lenMemoria := len(variables.UserMemory.Memory)
	variables.UserMemoryMutex.Unlock()

	if direccionFisica+len(valores) > lenMemoria {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "La escritura excede los límites de memoria")
		return
	}

	time.Sleep(time.Duration(variables.MemoryConfig.MemoryDelay) * time.Millisecond)

	for i, b := range valores {
		variables.UserMemoryMutex.Lock()
		variables.UserMemory.Memory[direccionFisica+i] = b
		variables.UserMemoryMutex.Unlock()
	}

	inicioFrame := direccionFisica / variables.MemoryConfig.PageSize
	finFrame := (direccionFisica + len(valores) - 1) / variables.MemoryConfig.PageSize

	variables.FramesOcupadosMutex.Lock()
	for f := inicioFrame; f <= finFrame; f++ {
		variables.BitMap[f] = true
	}
	variables.FramesOcupadosMutex.Unlock()

	slog.Info(fmt.Sprintf("##PID: %d - Escritura - Dir. Física: %d - Tamaño: %d - Datos: %s", PID, direccionFisica, len(valores), string(valores)))

	variables.ProcesosMutex.Lock()
	proceso.Metricas.MemoryWrites++
	variables.ProcesosMutex.Unlock()

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"resultado": "OK"})
}
