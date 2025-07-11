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
	var instancia *globals.InstanciaIO
	var recurso *globals.RecursoIO

	variables.IoMutex.Lock()
	for nombre, rec := range variables.IOs {
		for _, inst := range rec.Instancias {
			if inst.ProcesoEnIO != nil && inst.ProcesoEnIO.PID == uint(pid) {
				ioName = nombre
				instancia = inst
				recurso = rec
				break
			}
		}
		if instancia != nil {
			break
		}
	}
	variables.IoMutex.Unlock()

	if instancia == nil {
		log.Printf("No se encontró la instancia IO para el PID %d", pid)
		jsonR.RespondWithJSON(w, http.StatusNotFound, map[string]string{
			"status":  "error",
			"message": "Proceso no encontrado en IO",
		})
		return
	}

	manejarFinDeIO(instancia)
	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	log.Printf("Respondido OK al fin de IO de PID %d", pid)

	go func() {
		variables.IoMutex.Lock()
		defer variables.IoMutex.Unlock()
		despacharProximoEnCola(ioName, recurso)
	}()
}

func manejarFinDeIO(instancia *globals.InstanciaIO) {
	if funciones.EstaSuspendido(instancia.ProcesoEnIO) {
		log.Printf("********************************************************")
		log.Printf("Proceso %d estaba desuspendido y ahora se va a desuspender", instancia.ProcesoEnIO.PID)
		log.Printf("********************************************************")
		funciones.SetSuspReady(instancia.ProcesoEnIO)
		go funciones.PlanificadorLargoPlazo()
	} else {
		log.Printf("=========================================================")
		log.Printf("Proceso %d ha finalizado su IO y está listo para continuar", instancia.ProcesoEnIO.PID)
		log.Printf("=========================================================")
		funciones.SetReady(instancia.ProcesoEnIO)
	}
	instancia.ProcesoEnIO = nil
	instancia.Libre = true
}

func despacharProximoEnCola(ioName string, recurso *globals.RecursoIO) {
	if len(recurso.Cola) == 0 {
		log.Printf("No hay procesos en la cola de bloqueados para IO '%s'", ioName)
		return
	}

	proxProceso, nuevaCola := recurso.Cola[0], recurso.Cola[1:]
	recurso.Cola = nuevaCola

	instanciaAsignada := buscarInstanciaLibre(recurso)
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
}

func buscarInstanciaLibre(recurso *globals.RecursoIO) *globals.InstanciaIO {
	for _, inst := range recurso.Instancias {
		if inst.Libre && inst.Conectada {
			return inst
		}
	}
	return nil
}
