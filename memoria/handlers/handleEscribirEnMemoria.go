package handlers

import (
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
	"strconv"
)

func HandlerEscrituraMemoria(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	PIDstr := query.Get("PID")
	direccionStr := query.Get("direccionLogica")
	valorStr := query.Get("valor")

	PID, err := strconv.Atoi(PIDstr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	direccion, err := strconv.Atoi(direccionStr)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Dirección inválida")
		return
	}

	if len(valorStr) != 1 {
		jsonR.RespondWithError(w, http.StatusBadRequest, "El valor debe ser un solo byte")
		return
	}
	valor := valorStr[0]

	direccionFisica, err := funciones.ResolverDireccionFisica(uint(PID), uint(direccion))
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	variables.UserMemory.Memory[direccionFisica] = valor

	log.Printf("##PID: %d - Escritura - Dir. Física: %d - Tamaño: %d", PID, direccionFisica, 1)

	jsonR.RespondWithJSON(w, http.StatusOK, "OK")
}
