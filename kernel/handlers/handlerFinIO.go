package handlers

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/utils/globals"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func HandleFinIO(w http.ResponseWriter, r *http.Request) {
	variables.IoMutex.Lock()
	defer variables.IoMutex.Unlock()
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

	var ioName string
	var instanciaEncontrada *globals.InstanciaIO
	var recurso *globals.RecursoIO

	for nombre, rec := range variables.IOs {
		for _, inst := range rec.Instancias {
			if inst.ProcesoEnIO != nil && inst.ProcesoEnIO.PID == uint(pid) {
				ioName = nombre
				instanciaEncontrada = inst
				recurso = rec
				break
			}
		}
		if instanciaEncontrada != nil {
			break
		}
	}

	if instanciaEncontrada == nil {
		log.Printf("No se encontró la instancia IO para el PID %d", pid)
		jsonR.RespondWithJSON(w, http.StatusNotFound, map[string]string{"status": "error", "message": "Proceso no encontrado en IO"})
		return
	}

	if funciones.EstaSuspendido(instanciaEncontrada.ProcesoEnIO) {
		funciones.SetSuspReady(instanciaEncontrada.ProcesoEnIO)
		go funciones.PlanificadorLargoPlazo()
	} else {
		funciones.SetReady(instanciaEncontrada.ProcesoEnIO)
	}

	instanciaEncontrada.ProcesoEnIO = nil
	instanciaEncontrada.Libre = true

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	log.Printf("Respondido OK al fin de IO de PID %d", pid)

	go func() {
		variables.RecursoMutex.Lock()
		defer variables.RecursoMutex.Unlock()
		if len(recurso.Cola) == 0 {
			log.Printf("No hay procesos en la cola de bloqueados para IO '%s'", ioName)
			return
		}

		var proxProceso *globals.EntradaColaIO
		proxProceso, recurso.Cola = recurso.Cola[0], recurso.Cola[1:]

		var instanciaAsignada *globals.InstanciaIO
		for _, inst := range recurso.Instancias {
			if inst.Libre && inst.Conectada {
				instanciaAsignada = inst
				break
			}
		}

		if instanciaAsignada != nil {
			err := funciones.EnviarSolicitudIO(
				globals.BasicInterfazIO{
					Name:   recurso.Nombre,
					IP:     instanciaAsignada.IP,
					Puerto: instanciaAsignada.Puerto,
				},
				proxProceso.Proceso.PID,
				proxProceso.TiempoIO,
			)
			if err != nil {
				log.Printf("Error enviando solicitud IO al proceso %d: %v", proxProceso.Proceso.PID, err)
			} else {
				instanciaAsignada.ProcesoEnIO = proxProceso.Proceso
				instanciaAsignada.Libre = false
				log.Printf("Proceso %d movido a ejecución en IO '%s'", proxProceso.Proceso.PID, ioName)
			}
		} else {
			recurso.Cola = append([]*globals.EntradaColaIO{proxProceso}, recurso.Cola...)
			log.Printf("No hay instancias libres para IO '%s'. Proceso %d re-encolado.", ioName, proxProceso.Proceso.PID)
		}
	}()
}
