package handlers

import (
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
	"strconv"
)

func HandlerIO(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	ioName := query.Get("dispositivo")
	tiempoStr := query.Get("tiempo")
	pidStr := query.Get("PID")

	tiempo, err := strconv.Atoi(tiempoStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Tiempo inválido")
		return
	}
	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		log.Printf("Error al convertir PID: %s", err.Error())
		return
	}
	if ioName == "" {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Falta el parámetro 'dispositivo'")
		log.Printf("Error: solicitud IO sin parámetro 'dispositivo'")
		return
	}

	proceso, ok := variables.PCBAsociados[uint(pid)]
	if !ok {
		jsonR.RespondWithError(w, http.StatusBadRequest, "El proceso no existe")
		log.Printf("Error: solicitud IO para un proceso inexistente con PID %d", pid)
		return
	}

	variables.IoMutex.Lock()
	defer variables.IoMutex.Unlock()

	io, ok := variables.IOs[ioName]
	if !ok {
		funciones.SetExit(proceso)
		jsonR.RespondWithError(w, http.StatusBadRequest, "No se encuentra el dispositivo. Proceso enviado a EXIT.")
		log.Printf("Error: solicitud IO para un dispositivo inexistente '%s'. Proceso %d enviado a EXIT", ioName, proceso.PID)
		return
	}

	entradaCola := &globals.EntradaColaIO{
		Proceso:  proceso,
		TiempoIO: tiempo,
	}

	if io.Libre && io.ProcesoEnIO == nil {
		err := funciones.EnviarSolicitudIO(*io, proceso.PID, tiempo)
		if err != nil {
			jsonR.RespondWithError(w, http.StatusInternalServerError, "Error enviando solicitud a IO")
			log.Printf("Error al enviar solicitud de IO: %v", err)
			return
		}
		io.ProcesoEnIO = proceso
		io.Libre = false
		log.Printf("Proceso %d ejecutando en IO '%s' directamente", proceso.PID, ioName)
	} else {
		io.Cola = append(io.Cola, entradaCola)
		log.Printf("Proceso %d encolado en IO '%s' (tiempo: %d ms)", proceso.PID, ioName, tiempo)
	}

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
