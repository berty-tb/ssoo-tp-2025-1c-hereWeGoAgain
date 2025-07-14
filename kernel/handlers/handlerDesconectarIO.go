package handlers

import (
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func HandleDesconectarIO(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Name   string `json:"name"`
		IP     string `json:"ip"`
		Puerto int    `json:"puerto"`
	}

	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Error al decodificar JSON")
		return
	}

	if data.Name == "" || data.IP == "" || data.Puerto <= 0 {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "Faltan campos en la solicitud")
		return
	}

	slog.Debug("quiero iomutex por desconoxion de io")
	variables.IoMutex.Lock()
	slog.Debug("tomo iomutex por desconoxion de io")
	recurso, existe := variables.IOs[data.Name]
	if !existe {
		variables.IoMutex.Unlock()
		slog.Debug("libero iomutex por desconoxion de io")
		jsonR.RespondWithError(w, http.StatusNotFound, "No existe ese recurso IO")
		return
	}

	var nuevaLista []*globals.InstanciaIO
	var instanciaDesconectada *globals.InstanciaIO
	for _, inst := range recurso.Instancias {
		if inst.IP == data.IP && inst.Puerto == data.Puerto {
			instanciaDesconectada = inst
			continue
		}
		nuevaLista = append(nuevaLista, inst)
	}
	recurso.Instancias = nuevaLista
	variables.IoMutex.Unlock()
	slog.Debug("libero iomutex por desconoxion de io")

	if instanciaDesconectada != nil && instanciaDesconectada.ProcesoEnIO != nil {
		slog.Debug("quiero pcb mutex")
		variables.PCBmutex.Lock()
		slog.Debug("tomo pcb mutex")
		pcb, existe := variables.PCBAsociados[instanciaDesconectada.ProcesoEnIO.PID]
		variables.PCBmutex.Unlock()
		slog.Debug("libero pcb mutex")
		if existe {
			cpuID, ok := funciones.ObtenerIDCPU(pcb)
			if ok {
				slog.Debug("quiero procEjec mutex")
				variables.ProcEjecMutex.Lock()
				slog.Debug("tomo procEjec mutex")
				delete(variables.ProcesosEnEjecucion, cpuID)
				variables.ProcEjecMutex.Unlock()
				slog.Debug("libero procEjec mutex")
			}
			funciones.FinalizarProceso(pcb.PID)
			slog.Debug(fmt.Sprintf("Proceso %d movido a EXIT por desconexión de instancia IO '%s'", pcb.PID, data.Name))
		}
	}

	slog.Debug("quiero iomutex por desconoxion de io 2")
	variables.IoMutex.RLock()
	slog.Debug("tomo iomutex por desconoxion de io 2")
	quedanInstanciasConectadas := false
	for _, inst := range variables.IOs[data.Name].Instancias {
		if inst.Conectada {
			quedanInstanciasConectadas = true
			break
		}
	}

	colados := recurso.Cola
	variables.IoMutex.RUnlock()
	slog.Debug("libero iomutex por desconoxion de io 2")

	if !quedanInstanciasConectadas {
		for _, entrada := range colados {
			slog.Debug("quiero pcb mutex")
			variables.PCBmutex.Lock()
			slog.Debug("tomo pcb mutex")
			pcb, existe := variables.PCBAsociados[entrada.Proceso.PID]
			variables.PCBmutex.Unlock()
			slog.Debug("libero pcb mutex")
			if existe {
				cpuID, ok := funciones.ObtenerIDCPU(pcb)
				if ok {
					slog.Debug("quiero procEjec mutex")
					variables.ProcEjecMutex.Lock()
					slog.Debug("tomo procEjec mutex")
					delete(variables.ProcesosEnEjecucion, cpuID)
					variables.ProcEjecMutex.Unlock()
					slog.Debug("libero procEjec mutex")
				}
				funciones.FinalizarProceso(pcb.PID)
				slog.Info(fmt.Sprintf("## (%d) Pasa del estado BLOCKED a EXIT", pcb.PID))
			}
		}
		slog.Debug("quiero iomutex por desconoxion de io 3")
		variables.IoMutex.Lock()
		slog.Debug("tomo iomutex por desconoxion de io 3")
		recurso.Cola = nil
		delete(variables.IOs, data.Name)
		variables.IoMutex.Unlock()
		slog.Debug("libero iomutex por desconoxion de io 3")
	}

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
