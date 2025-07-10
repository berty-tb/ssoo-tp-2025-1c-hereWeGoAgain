package handlers

import (
	"encoding/json"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"log"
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

	variables.IoMutex.Lock()
	recurso, existe := variables.IOs[data.Name]
	if !existe {
		variables.IoMutex.Unlock()
		jsonR.RespondWithError(w, http.StatusNotFound, "No existe ese recurso IO")
		log.Printf("Intento de desconectar IO inexistente: %s", data.Name)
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

	log.Printf("Instancia desconectada de IO '%s': %s:%d", data.Name, data.IP, data.Puerto)

	if instanciaDesconectada != nil && instanciaDesconectada.ProcesoEnIO != nil {
		variables.PCBmutex.Lock()
		pcb, existe := variables.PCBAsociados[instanciaDesconectada.ProcesoEnIO.PID]
		variables.PCBmutex.Unlock()
		if existe {
			funciones.FinalizarProceso(pcb.PID)
			log.Printf("Proceso %d movido a EXIT por desconexión de instancia IO '%s'", pcb.PID, data.Name)
		}
	}

	variables.IoMutex.RLock()
	quedanInstanciasConectadas := false
	for _, inst := range variables.IOs[data.Name].Instancias {
		if inst.Conectada {
			quedanInstanciasConectadas = true
			break
		}
	}

	colados := recurso.Cola
	variables.IoMutex.RUnlock()

	if !quedanInstanciasConectadas {
		for _, entrada := range colados {
			variables.PCBmutex.Lock()
			pcb, existe := variables.PCBAsociados[entrada.Proceso.PID]
			variables.PCBmutex.Unlock()
			if existe {
				funciones.FinalizarProceso(pcb.PID)
				log.Printf("Proceso %d movido a EXIT por falta total de instancias IO '%s'", pcb.PID, data.Name)
			}
		}
		variables.IoMutex.Lock()
		recurso.Cola = nil
		delete(variables.IOs, data.Name)
		variables.IoMutex.Unlock()
	}

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
