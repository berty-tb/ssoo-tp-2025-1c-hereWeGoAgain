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

	variables.IoMutex.Lock()
	for nombre, rec := range variables.IOs {
		for _, inst := range rec.Instancias {
			if inst.ProcesoEnIO != nil && inst.ProcesoEnIO.PID == uint(pid) {
				slog.Info(fmt.Sprintf("## (%d) Finalizando IO en %s", pid, nombre))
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
		jsonR.RespondWithJSON(w, http.StatusNotFound, map[string]string{
			"status":  "error",
			"message": "Proceso no encontrado en IO",
		})
		return
	}

	manejarFinDeIO(instancia)

	variables.PCBmutex.Lock()
	_, ok := variables.PCBAsociados[uint(pid)]
	variables.PCBmutex.Unlock()

	if ok {
		slog.Info(fmt.Sprintf("## (%d) Finalizo IO y pasa a READY", pid))
	}

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})

	go func() {
		despacharProximoEnCola(ioName, recurso)
	}()
}

func manejarFinDeIO(instancia *globals.InstanciaIO) {
	variables.PCBmutex.Lock()
	_, ok := variables.PCBAsociados[instancia.ProcesoEnIO.PID]
	variables.PCBmutex.Unlock()
	if !ok {
		variables.IoMutex.Lock()
		instancia.ProcesoEnIO = nil
		instancia.Libre = true
		variables.IoMutex.Unlock()
		return
	}
	if funciones.EstaSuspendido(instancia.ProcesoEnIO) {
		funciones.SacarDeColaPorPID(funciones.ColaSuspBlocked, instancia.ProcesoEnIO.PID)
		funciones.SetSuspReady(instancia.ProcesoEnIO)
		go funciones.PlanificadorLargoPlazo()
	} else {
		variables.PCBmutex.Lock()
		_, ok = variables.PCBAsociados[instancia.ProcesoEnIO.PID]
		variables.PCBmutex.Unlock()
		if !ok {
			return
		}
		funciones.SacarDeColaPorPID(funciones.ColaBlocked, instancia.ProcesoEnIO.PID)
		variables.IoMutex.Lock()
		procesosEnIO := instancia.ProcesoEnIO
		variables.IoMutex.Unlock()
		funciones.SetReady(procesosEnIO)
	}
	variables.IoMutex.Lock()
	instancia.ProcesoEnIO = nil
	instancia.Libre = true
	variables.IoMutex.Unlock()
}

// todo: ver bien esto, verificar si falta un mutex dentro de recurso IO.
func despacharProximoEnCola(ioName string, recurso *globals.RecursoIO) {
	variables.IoMutex.Lock()
	lenCola := len(recurso.Cola)
	variables.IoMutex.Unlock()
	if lenCola == 0 {
		return
	}

	variables.IoMutex.Lock()
	proxProceso, nuevaCola := recurso.Cola[0], recurso.Cola[1:]
	recurso.Cola = nuevaCola
	variables.IoMutex.Unlock()

	instanciaAsignada := buscarInstanciaLibre(recurso)
	if instanciaAsignada != nil {
		err := funciones.EnviarSolicitudIO(
			globals.BasicInterfazIO{
				Name:   ioName, // todo: checkear esto bien
				IP:     instanciaAsignada.IP,
				Puerto: instanciaAsignada.Puerto,
			},
			proxProceso.Proceso.PID,
			proxProceso.TiempoIO,
		)
		if err != nil {
			slog.Error(fmt.Sprintf("Error enviando solicitud IO al proceso %d: %v", proxProceso.Proceso.PID, err))
		} else {
			variables.IoMutex.Lock()
			instanciaAsignada.ProcesoEnIO = proxProceso.Proceso
			instanciaAsignada.Libre = false
			variables.IoMutex.Unlock()
		}
	} else {
		variables.IoMutex.Lock()
		recurso.Cola = append([]*globals.EntradaColaIO{proxProceso}, recurso.Cola...)
		variables.IoMutex.Unlock()
	}
}

func buscarInstanciaLibre(recurso *globals.RecursoIO) *globals.InstanciaIO {
	variables.IoMutex.Lock()
	defer variables.IoMutex.Unlock()
	for _, inst := range recurso.Instancias {
		if inst.Libre && inst.Conectada {
			return inst
		}
	}

	return nil
}
