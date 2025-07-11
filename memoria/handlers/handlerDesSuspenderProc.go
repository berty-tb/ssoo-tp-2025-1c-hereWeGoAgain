package handlers

import (
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
	"strconv"
)

func HandlerDesSuspenderProceso(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	PIDstr := query.Get("PID")
	pid, err := strconv.Atoi(PIDstr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}
	paginas, ok := variables.SwapTable[uint(pid)]
	if !ok {
		jsonR.RespondWithJSON(w, http.StatusInternalServerError, "el proceso no tiene entradas en SWAP")
		log.Printf("Desuspendido: el proceso con PID %d no tiene entradas en SWAP", pid)
		return
	}
	marcosNecesarios := len(paginas)
	if !funciones.HayMarcosLibres(marcosNecesarios) {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "no hay marcos suficientes")
		return
	}
	for nroPagina, entry := range paginas {
		contenido := make([]byte, variables.MemoryConfig.PageSize)
		_, err := variables.SwapFile.ReadAt(contenido, int64(entry.Offset))
		if err != nil {
			jsonR.RespondWithError(w, http.StatusInternalServerError, "error al leer de SWAP")
			return
		}

		marco, err := funciones.AsignarMarco()
		if err != nil {
			jsonR.RespondWithError(w, http.StatusInternalServerError, "no hay marcos suficientes")
			return
		}
		start := marco * variables.MemoryConfig.PageSize
		copy(variables.UserMemory.Memory[start:start+variables.MemoryConfig.PageSize], contenido)

		direccionLogica := int(nroPagina) * variables.MemoryConfig.PageSize
		indices, _ := funciones.TraducirDireccionLogica(uint(direccionLogica))

		variables.ProcesosMutex.RLock()
		tablaRaiz := variables.Procesos[uint(pid)].TablaRaiz
		variables.ProcesosMutex.RUnlock()

		entradaHoja := funciones.ObtenerOCrearEntradaTabla(tablaRaiz, indices, variables.MemoryConfig.EntriesPerPage)
		entradaHoja.NumeroMarco = marco
		entradaHoja.Presente = true
		entradaHoja.Modificado = false

		delete(paginas, nroPagina)
	}
	delete(variables.SwapTable, uint(pid))

	variables.ProcesosMutex.Lock()
	variables.Procesos[uint(pid)].Metricas.UserMemoryUploads++
	variables.ProcesosMutex.Unlock()

	log.Printf("Desuspendido: el proceso con PID %d ha sido des-suspendido correctamente", pid)
	
	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"mensaje": "Proceso des-suspendido correctamente"})
}
