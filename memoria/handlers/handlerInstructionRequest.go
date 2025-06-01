package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

/*HandleInstructionRequest Manejar pedido de instruccion de la CPU*/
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

		instrucciones, ok := memoria[uint(pid)]
		if !ok {
			jsonR.RespondWithError(w, http.StatusNotFound, fmt.Sprintf("No se encontró el PID %d", pid))
			return
		}

		if pc < 0 || pc >= len(instrucciones) {
			jsonR.RespondWithError(w, http.StatusBadRequest, fmt.Sprintf("error: PC %d fuera de rango", pc))
			return
		}

		instruccion := instrucciones[pc]

		//log obligatorio
		log.Printf("##PID: %v - Obtener instruccion: %v - Instrucción: %v\n", pid, pc, instruccion)
		variables.ProcesosMutex.Lock()
		variables.Procesos[uint(pid)].Metricas.InstructionsSent++
		variables.ProcesosMutex.Unlock()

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
