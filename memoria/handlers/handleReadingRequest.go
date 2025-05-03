package handlers

import (
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
	"strconv"
)

func HandlerLecturaMemoria(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	PIDstr := query.Get("PID")
	direccionStr := query.Get("direccionLogica")

	PID, err := strconv.ParseUint(PIDstr, 10, 32)

	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	direccion, err := strconv.ParseUint(direccionStr, 10, 32)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Dirección inválida")
		return
	}

	direccionFisica, err := funciones.ResolverDireccionFisica(uint(PID), uint(direccion))
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if direccionFisica >= uint(len(variables.UserMemory.Memory)) {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Acceso fuera del rango de memoria")
		return
	}

	valor := variables.UserMemory.Memory[direccionFisica]

	log.Printf("##PID: %d - Lectura - Dir. Física: %d - Tamaño: %d", PID, direccionFisica, 1)

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"valor": string(valor)})
}
