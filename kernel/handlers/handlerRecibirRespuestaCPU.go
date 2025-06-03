package handlers

import (
	"encoding/json"
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
)

func RecibirRespuestaCPU() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		decoder := json.NewDecoder(r.Body)
		answer := globals.RespuestaCPU{}

		err := decoder.Decode(&answer)
		if err != nil {
			jsonR.RespondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		log.Printf("Respuesta recibida: %+v", answer)
		log.Printf("Motivo: %s", answer.Motivo)

		funciones.ProcesarMotivoDevolucion(answer)
		jsonR.RespondWithJSON(w, http.StatusOK, answer)
	}
}
