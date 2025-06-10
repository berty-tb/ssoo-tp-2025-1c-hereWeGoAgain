package handlers

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func HandleFinIO(w http.ResponseWriter, r *http.Request) {
	pidStr := r.URL.Query().Get("pid")

	if pidStr == "" {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Falta el parámetro 'pid'")
		log.Printf("Error: fin de IO sin parámetro 'pid'")
		return
	}

	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Parámetro 'pid' inválido")
		log.Printf("Error: parámetro 'pid' inválido: %s", pidStr)
		return
	}

	variables.IoMutex.RLock()
	ioInstancias := variables.IOs
	variables.IoMutex.RUnlock()

	var ioName string
	for name, io := range ioInstancias {
		if io.ProcesoEnIO != nil && io.ProcesoEnIO.PID == uint(pid) {
			ioName = name
			break
		}
	}

	if ioName == "" {
		log.Printf("No se encontró la instancia IO para el PID %d", pid)
		jsonR.RespondWithJSON(w, http.StatusNotFound, map[string]string{"status": "error", "message": "Proceso no encontrado en IO"})
		return
	}

	variables.IoMutex.RLock()
	io := variables.IOs[ioName]
	variables.IoMutex.RUnlock()

	if io.ProcesoEnIO != nil {
		io.ProcesoEnIO.ME.TimesBlocked++

		// TODO: desbloquear?
		// no debería desbloquearse el proceso y pasar a ready?
	}

	io.ProcesoEnIO = nil
	io.Libre = true

	if len(io.Cola) > 0 {
		proxProceso := io.Cola[0]
		io.Cola = io.Cola[1:]
		err := funciones.EnviarSolicitudIO(*io, proxProceso.Proceso.PID, proxProceso.TiempoIO)
		if err != nil {
			return
		}
		io.ProcesoEnIO = proxProceso.Proceso
		io.Libre = false
		log.Printf("Proceso %d movido a ejecución en IO '%s'", proxProceso.Proceso.PID, ioName)
	} else {
		log.Printf("No hay procesos en la cola de bloqueados para IO '%s'", ioName)
	}
	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})

}
