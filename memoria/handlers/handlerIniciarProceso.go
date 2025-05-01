package handlers

import (
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
)

// HandlerIniciarProceso Iniciar proceso
func HandlerIniciarProceso(instrucciones map[uint][]string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		decoder := json.NewDecoder(r.Body)

		params := globals.InstructionsFIle{}
		err := decoder.Decode(&params)

		if err != nil {
			jsonR.RespondWithError(w, 400, "Error al decodificar el mensaje")
		}

		if _, existe := variables.Procesos[params.PID]; existe {
			jsonR.RespondWithError(w, http.StatusBadRequest, "El PID ya esta asociado a un proceso")
			return
		}

		if !funciones.HayMemoriaParaProceso(params.Size) {
			jsonR.RespondWithError(w, http.StatusBadRequest, fmt.Sprintf("No hay memoria suficiente para el proceso %d", params.PID))
		}

		err = funciones.LeerPseudocodigo(params.PID, params.Path, instrucciones)
		if err != nil {
			jsonR.RespondWithError(w, 400, err.Error())
		}

		tablaRaizID, err := funciones.CrearTablasParaProceso(params.PID)
		if err != nil {
			jsonR.RespondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Error al crear tablas para el proceso %d: %s", params.PID, err.Error()))
			return
		}

		log.Printf("## PID: %d - Proceso Creado - Tamaño: %d\n", params.PID, params.Size)

		idTabla := funciones.ObtenerIdentificadorTabla(tablaRaizID)
		var process = globals.InitProcess{PID: params.PID, Estado: "NEW", TablaRaizID: idTabla}

		jsonR.RespondWithJSON(w, http.StatusOK, process)
	}
}
