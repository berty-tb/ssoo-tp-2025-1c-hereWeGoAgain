package handlers

import (
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log/slog"
	"math"
	"net/http"
)

func HandlerIniciarProceso(instrucciones map[uint][]string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		decoder := json.NewDecoder(r.Body)

		params := globals.InstructionsFIle{}
		err := decoder.Decode(&params)
		if err != nil {
			jsonR.RespondWithError(w, 400, "Error al decodificar el mensaje")
			return
		}
		
		variables.ProcesosMutex.RLock()
		_, existe := variables.Procesos[params.PID]
		variables.ProcesosMutex.RUnlock()
		if existe {
			jsonR.RespondWithError(w, http.StatusBadRequest, "El PID ya está asociado a un proceso")
			return
		}

		if !funciones.HayMarcosLibres(int(math.Ceil(float64(params.Size) / float64(variables.MemoryConfig.PageSize)))) {
			jsonR.RespondWithError(w, http.StatusBadRequest, fmt.Sprintf("No hay memoria suficiente para el proceso %d", params.PID))
			return
		}

		err = funciones.LeerPseudocodigo(params.PID, params.Path, instrucciones)
		if err != nil {
			jsonR.RespondWithError(w, 400, err.Error())
			return
		}

		err = funciones.CrearTablasYAsignarFrames(params.PID, params.Size)
		if err != nil {
			jsonR.RespondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Error al crear tablas y asignar frames para el proceso %d: %s", params.PID, err.Error()))
			return
		}

		slog.Info(fmt.Sprintf("## PID: %d - Proceso Creado - Tamaño: %d bytes", params.PID, params.Size))

		variables.ProcesosMutex.RLock()
		tablaRaiz := variables.Procesos[params.PID].TablaRaiz
		variables.ProcesosMutex.RUnlock()

		process := globals.InitProcess{
			PID:       params.PID,
			Estado:    "NEW",
			TablaRaiz: tablaRaiz,
		}

		jsonR.RespondWithJSON(w, http.StatusOK, process)
	}
}
