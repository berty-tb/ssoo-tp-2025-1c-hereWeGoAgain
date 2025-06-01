package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"os"
	"strconv"
	"time"
)

func HandleMemoryDump(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	PIDstr := query.Get("PID")

	PID, err := strconv.Atoi(PIDstr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	timeStamp := time.Now().Format("20060102-150405")
	fileName := fmt.Sprintf("%d-%s.dmp", PID, timeStamp)
	fullPath := fmt.Sprintf("%s%s", variables.MemoryConfig.DumpPath, fileName)

	file, err := os.Create(fullPath)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "Error creating file: "+err.Error())
		return
	}
	defer file.Close()

	tamanioPagina := variables.MemoryConfig.PageSize
	variables.ProcesosMutex.RLock()
	proceso := variables.Procesos[uint(PID)]
	variables.ProcesosMutex.RUnlock()
	
	marcos := funciones.ObtenerMarcosDesdeTabla(proceso.TablaRaiz)

	for _, marco := range marcos {
		inicio := marco * tamanioPagina
		fin := inicio + tamanioPagina
		if fin > len(variables.UserMemory.Memory) {
			jsonR.RespondWithError(w, http.StatusBadRequest, "Error: acceso fuera de rango de memoria")
			return
		}

		_, err := file.Write(variables.UserMemory.Memory[inicio:fin])
		if err != nil {
			jsonR.RespondWithError(w, http.StatusInternalServerError, "Error writing file: "+err.Error())
			return
		}
	}

	jsonR.RespondWithJSON(w, 200, "Dump de memoria exitoso")
}
