package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func HandleInstructionRequest(memoria map[uint][]string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

		pidStr := query.Get("PID")
		pcStr := query.Get("PC")

		pid, err1 := strconv.Atoi(pidStr)
		pc, err2 := strconv.Atoi(pcStr)

		if err1 != nil || err2 != nil {
			jsonR.RespondWithError(w, http.StatusBadRequest, "Error al decodificar el mensaje")
			return
		}

		variables.MemoriaMutex.RLock()
		instrucciones, ok := memoria[uint(pid)]
		variables.MemoriaMutex.RUnlock()

		if !ok {
			jsonR.RespondWithError(w, http.StatusNotFound, fmt.Sprintf("No se encontró el PID %d", pid))
			return
		}

		if pc < 0 || pc >= len(instrucciones) {
			jsonR.RespondWithError(w, http.StatusBadRequest, fmt.Sprintf("error: PC %d fuera de rango", pc))
			return
		}

		time.Sleep(time.Duration(variables.MemoryConfig.MemoryDelay) * time.Millisecond)

		variables.ProcesosMutex.Lock()
		proceso, ok := variables.Procesos[uint(pid)]
		if ok && proceso != nil {
			proceso.Metricas.InstructionsSent++
		}
		variables.ProcesosMutex.Unlock()

		instruccion := instrucciones[pc]

		slog.Info(fmt.Sprintf("##PID: %v - Obtener instruccion: %v - Instrucción: %v", pid, pc, instruccion))

		answer := globals.RespuestaInstruccion{
			InterfazProceso: globals.InterfazProceso{
				PID: uint(pid),
				PC:  uint(pc),
			},
			Instruccion: instruccion,
		}
		jsonR.RespondWithJSON(w, http.StatusOK, answer)
	}
}
