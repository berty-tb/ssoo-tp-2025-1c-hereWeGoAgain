package handlers

import (
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func HandlerEscrituraMemoria(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	PIDstr := query.Get("PID")
	direccionStr := query.Get("direccionFisica")

	PID, err := strconv.Atoi(PIDstr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	direccionFisica, err := strconv.Atoi(direccionStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Dirección física inválida")
		return
	}

	valores, err := io.ReadAll(r.Body)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "No se pudo leer el cuerpo del request")
		return
	}
	defer r.Body.Close()

	if len(valores) == 0 {
		jsonR.RespondWithError(w, http.StatusBadRequest, "No se recibió ningún valor para escribir")
		return
	}

	if direccionFisica+len(valores) > len(variables.UserMemory.Memory) {
		jsonR.RespondWithError(w, http.StatusBadRequest, "La escritura excede los límites de memoria")
		return
	}

	for i, b := range valores {
		variables.UserMemory.Memory[direccionFisica+i] = b
	}

	log.Printf("##PID: %d - Escritura - Dir. Física: %d - Tamaño: %d - Datos: %s", PID, direccionFisica, len(valores), string(valores))
	variables.Procesos[uint(PID)].Metricas.MemoryWrites++

	jsonR.RespondWithJSON(w, http.StatusOK, "OK")
}
