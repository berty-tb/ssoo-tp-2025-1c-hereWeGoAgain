package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"io"
	"log"
	"net/http"
	"strconv"
)

func HandlerActualizarPagina(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	PIDstr := query.Get("PID")
	direccionStr := query.Get("direccionFisica")

	PID, err := strconv.Atoi(PIDstr)

	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	variables.ProcesosMutex.RLock()
	_, ok := variables.Procesos[uint(PID)]
	variables.ProcesosMutex.RUnlock()
	
	if !ok {
		jsonR.RespondWithError(w, http.StatusBadRequest, "No hay proceso asociado al PID")
		return
	}

	direccionFisica, err := strconv.Atoi(direccionStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Dirección física inválida")
		return
	}

	tamanioPagina := variables.MemoryConfig.PageSize
	if direccionFisica%tamanioPagina != 0 {
		jsonR.RespondWithError(w, http.StatusBadRequest, "La dirección física no está alineada al inicio de una página")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "Error al leer el cuerpo de la solicitud")
		return
	}
	defer r.Body.Close()

	if len(body) != tamanioPagina {
		jsonR.RespondWithError(w, http.StatusBadRequest, fmt.Sprintf("Se esperaban %d bytes, pero se recibieron %d", tamanioPagina, len(body)))
		return
	}

	// Verificamos que no nos pasemos del límite de memoria
	if direccionFisica+tamanioPagina > len(variables.UserMemory.Memory) {
		jsonR.RespondWithError(w, http.StatusBadRequest, "La escritura excede el tamaño de la memoria")
		return
	}

	copy(variables.UserMemory.Memory[direccionFisica:], body)

	log.Printf("##PID: %d - Escritura - Dir. Física: %d - Tamaño: %d", PID, direccionFisica, len(body))

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"estado": "OK"})
}
