package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

func HandlerLecturaMemoria(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	PIDstr := query.Get("PID")
	direccionStr := query.Get("direccionFisica")
	tamanioStr := query.Get("tamanio")

	PID, err := strconv.ParseUint(PIDstr, 10, 32)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	direccionFisica, err := strconv.ParseUint(direccionStr, 10, 32)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Dirección física inválida")
		return
	}

	tamanio, err := strconv.ParseUint(tamanioStr, 10, 32)
	if err != nil || tamanio == 0 {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Tamaño inválido o cero")
		return
	}

	time.Sleep(time.Duration(variables.MemoryConfig.MemoryDelay) * time.Millisecond)

	variables.UserMemoryMutex.Lock()
	memoria := variables.UserMemory.Memory
	variables.UserMemoryMutex.Unlock()
	
	inicio := uint(direccionFisica)
	final := inicio + uint(tamanio)

	if final > uint(len(memoria)) {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Lectura fuera del rango de memoria")
		return
	}

	variables.ProcesosMutex.Lock()
	proceso, existe := variables.Procesos[uint(PID)]
	if !existe {
		variables.ProcesosMutex.Unlock()
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID no encontrado")
		return
	}
	proceso.Metricas.MemoryReads++
	variables.ProcesosMutex.Unlock()

	valor := memoria[inicio:final]

	slog.Info(fmt.Sprintf("##PID: %d - Lectura - Dir. Física: %d - Tamaño: %d", PID, direccionFisica, tamanio))

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"valor": string(valor)})
}
