package handlers

import (
	"encoding/json"
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
)

func HandleFinIO(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PID int `json:"pid"`
	}

	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Error al decodificar el cuerpo")
		log.Printf("Error al recibir fin de IO: %s", err.Error())
		return
	}

	var ioName string
	for name, proceso := range variables.IOExecuting {
		if proceso != nil && proceso.PID == uint(body.PID) {
			ioName = name
			break
		}
	}

	if ioName == "" {
		log.Printf("No se encontró la instancia IO para el PID %d", body.PID)
		jsonR.RespondWithJSON(w, http.StatusNotFound, map[string]string{"status": "error", "message": "Proceso no encontrado en IO"})
		return
	}

	proceso := variables.IOExecuting[ioName]
	if proceso != nil {
		proceso.ME.TimesBlocked++
	}

	variables.IOExecuting[ioName] = nil

	if len(variables.IOBlockedCola[ioName]) > 0 {
		proceso = variables.IOBlockedCola[ioName][0]
		variables.IOBlockedCola[ioName] = variables.IOBlockedCola[ioName][1:]
		funciones.EnviarSolicitudIO(variables.IOmodules[ioName], proceso.PID, int(proceso.MT.TimeSpentBlocked))
		variables.IOExecuting[ioName] = proceso
		log.Printf("Proceso %d movido a ejecución en IO '%s'", proceso.PID, ioName)
	} else {
		log.Printf("No hay procesos en la cola de bloqueados para IO '%s'", ioName)
	}

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
