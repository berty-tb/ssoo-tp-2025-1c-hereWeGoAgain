package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func HandleMemoryDump(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	PIDstr := query.Get("PID")

	PIDu64, err := strconv.ParseUint(PIDstr, 10, 32)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}
	PID := uint(PIDu64)

	variables.ProcesosMutex.RLock()
	proceso, ok := variables.Procesos[PID]
	variables.ProcesosMutex.RUnlock()
	if !ok || proceso == nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "No hay proceso asociado al PID")
		return
	}

	timeStamp := time.Now().Format("20060102-150405")
	fileName := fmt.Sprintf("%d-%s.dmp", PID, timeStamp)
	fullPath := filepath.Join(variables.MemoryConfig.DumpPath, fileName)

	file, err := os.Create(fullPath)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "Error creando archivo dump: "+err.Error())
		return
	}
	defer file.Close()

	tamanioPagina := variables.MemoryConfig.PageSize
	marcos := funciones.ObtenerMarcosDesdeTabla(proceso.TablaRaiz)
	if len(marcos) == 0 {
		jsonR.RespondWithError(w, http.StatusBadRequest, "El proceso no tiene marcos asignados")
		return
	}

	for _, marco := range marcos {
		inicio := marco * tamanioPagina
		fin := inicio + tamanioPagina

		variables.UserMemoryMutex.Lock()
		lenMemory := len(variables.UserMemory.Memory)
		variables.UserMemoryMutex.Unlock()
		if inicio < 0 || fin > lenMemory {
			jsonR.RespondWithError(w, http.StatusBadRequest, "Error: acceso fuera de rango de memoria")
			return
		}
		variables.UserMemoryMutex.Lock()
		contenido := variables.UserMemory.Memory[inicio:fin]
		variables.UserMemoryMutex.Unlock()
		_, err := file.Write(contenido)
		if err != nil {
			jsonR.RespondWithError(w, http.StatusInternalServerError, "Error escribiendo archivo dump: "+err.Error())
			return
		}
	}

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{
		"estado":  "Dump de memoria exitoso",
		"archivo": fullPath,
	})
}
