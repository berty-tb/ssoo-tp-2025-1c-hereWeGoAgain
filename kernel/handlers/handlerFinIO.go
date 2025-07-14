package handlers

import (
	"fmt"
	"log/slog"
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
		slog.Error(fmt.Sprintf("Error: fin de IO sin parámetro 'pid'"))
		return
	}

	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Parámetro 'pid' inválido")
		slog.Error(fmt.Sprintf(fmt.Sprintf("Error: parámetro 'pid' inválido: %s", pidStr)))
		return
	}

	var ioName string
	var instancia *globals.InstanciaIO
	var recurso *globals.RecursoIO

	slog.Debug("quiero tomar iomutex por fin de io")
	variables.IoMutex.Lock()
	slog.Debug("tomé iomutex por fin de io")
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
	slog.Debug("libero iomutex por fin de io")

	if instancia == nil {
		jsonR.RespondWithJSON(w, http.StatusNotFound, map[string]string{
			"status":  "error",
			"message": "Proceso no encontrado en IO",
		})
		return
	}

	manejarFinDeIO(instancia)

	slog.Info(fmt.Sprintf("## (%d) Finalizo IO y pasa a READY", pid))

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})

	go func() {
		slog.Debug("quiero iomutex por fin de io para despachar proximo")
		variables.IoMutex.Lock()
		slog.Debug("tomo iomutex por fin de io para despachar proximo")
		defer variables.IoMutex.Unlock()
		defer slog.Debug("libero iomutex por fin de io para despachar proximo")
		despacharProximoEnCola(ioName, recurso)
	}()
}

func manejarFinDeIO(instancia *globals.InstanciaIO) {
	if funciones.EstaSuspendido(instancia.ProcesoEnIO) {
		funciones.SacarDeColaPorPID(funciones.ColaSuspBlocked, instancia.ProcesoEnIO.PID)
		funciones.SetSuspReady(instancia.ProcesoEnIO)
		go funciones.PlanificadorLargoPlazo()
	} else {
		funciones.SacarDeColaPorPID(funciones.ColaBlocked, instancia.ProcesoEnIO.PID)
		funciones.SetReady(instancia.ProcesoEnIO)
	}
	instancia.ProcesoEnIO = nil
	instancia.Libre = true
}

func despacharProximoEnCola(ioName string, recurso *globals.RecursoIO) {
	if len(recurso.Cola) == 0 {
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
			slog.Error(fmt.Sprintf("Error enviando solicitud IO al proceso %d: %v", proxProceso.Proceso.PID, err))
		} else {
			instanciaAsignada.ProcesoEnIO = proxProceso.Proceso
			instanciaAsignada.Libre = false
		}
	} else {
		recurso.Cola = append([]*globals.EntradaColaIO{proxProceso}, recurso.Cola...)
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
