package handlers

import (
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
)

func HandleDesconectarIO(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Falta el parámetro 'name'")
		log.Printf("Error: desconexión de IO sin parámetro 'name'")
		return
	}

	variables.IoMutex.Lock()
	io, existe := variables.IOs[name]
	variables.IoMutex.Unlock()

	if !existe {
		jsonR.RespondWithError(w, http.StatusNotFound, "No existe el módulo IO")
		log.Printf("Intento de desconexión de IO inexistente: '%s'", name)
		return
	}

	if io.ProcesoEnIO != nil {
		if pcb, exist := variables.PCBAsociados[io.ProcesoEnIO.PID]; exist {
			funciones.SetExit(pcb)
			log.Printf("Proceso %d movido a EXIT por desconexión de IO '%s'", pcb.PID, name)
		}
	}

	for _, proceso := range io.Cola {
		if pcb, exist := variables.PCBAsociados[proceso.Proceso.PID]; exist {
			funciones.SetExit(pcb)
			log.Printf("Proceso %d movido a EXIT por desconexión de IO '%s'", pcb.PID, name)
		}
	}

	variables.IoMutex.Lock()
	delete(variables.IOs, name)
	variables.IoMutex.Unlock()

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
