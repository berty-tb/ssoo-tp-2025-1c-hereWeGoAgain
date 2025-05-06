package handlers

import (
	"encoding/json"
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
)

func HandleDesconectarIO(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}

	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Error al decodificar el cuerpo")
		log.Printf("Error al recibir desconexión de IO: %s", err.Error())
		return
	}

	log.Printf("Desconexión de IO recibida para el módulo: %s", body.Name)

	if proceso := variables.IOExecuting[body.Name]; proceso != nil {
		funciones.SetExit(*proceso)
		log.Printf("Proceso %d movido a EXIT por desconexión de IO '%s'", proceso.PID, body.Name)
	}

	for _, proceso := range variables.IOBlockedCola[body.Name] {
		funciones.SetExit(*proceso)
		log.Printf("Proceso %d movido a EXIT por desconexión de IO '%s'", proceso.PID, body.Name)
	}

	delete(variables.IOmodules, body.Name)
	delete(variables.IOExecuting, body.Name)
	delete(variables.IOBlockedCola, body.Name)

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
