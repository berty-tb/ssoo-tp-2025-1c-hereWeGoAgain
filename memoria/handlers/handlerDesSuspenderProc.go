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
		jsonR.RespondWithError(w, http.StatusInternalServerError, "el proceso no entradas")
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
		tabla := variables.Procesos[uint(pid)].TablaRaiz

		for i := 0; i < len(indices)-1; i++ {
			tabla = tabla.Entradas[indices[i]].SiguienteNivel
		}

		final := tabla.Entradas[indices[len(indices)-1]]
		final.NumeroMarco = marco
		final.Presente = true
	}

	delete(variables.SwapTable, uint(pid))

	log.Printf("##PID: %d - Proceso des-suspendido correctamente", pid)
	variables.Procesos[uint(pid)].Metricas.UserMemoryUploads++
	
	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"mensaje": "Proceso des-suspendido correctamente"})
}
