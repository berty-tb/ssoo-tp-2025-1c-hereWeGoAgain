package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"strconv"
	"time"
)

func HandlerAccesoTabla(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	PIDstr := query.Get("PID")
	direccionFisicaStr := query.Get("direccionFisica")

	direccionFisica, err := strconv.ParseUint(direccionFisicaStr, 10, 64)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "direccionFisica inválida")
		return
	}

	PID, err := strconv.ParseUint(PIDstr, 10, 64)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "PID inválido")
		return
	}

	marco, err := AccederATablaPaginasDesdeFisica(uint(PID), uint(direccionFisica))
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]int{"marco": marco})
}

func AccederATablaPaginasDesdeFisica(PID uint, direccionFisica uint) (int, error) {
	tamanioPagina := uint(variables.MemoryConfig.PageSize)
	numeroPagina := direccionFisica / tamanioPagina

	indices, _ := funciones.TraducirDireccionLogica(numeroPagina)
	tablaActual := variables.Procesos[PID].TablaRaiz
	
	for nivel, indice := range indices {
		// Simulamos el retardo de acceso a cada nivel
		time.Sleep(time.Duration(variables.MemoryConfig.MemoryDelay) * time.Millisecond)

		if indice >= len(tablaActual.Entradas) {
			return -1, fmt.Errorf("índice fuera de rango en nivel %d", nivel)
		}

		entrada := tablaActual.Entradas[indice]

		if nivel < variables.MemoryConfig.NumberOfLevels-1 {
			if entrada.SiguienteNivel == nil {
				nuevaTabla := funciones.CrearTabla()
				entrada.SiguienteNivel = nuevaTabla
				entrada.Presente = true
			}
			tablaActual = entrada.SiguienteNivel
		} else {
			if entrada.NumeroMarco == -1 {
				return -1, fmt.Errorf("el marco no está asignado")
			}
			return entrada.NumeroMarco, nil
		}
	}

	return -1, fmt.Errorf("no se pudo acceder a la tabla de páginas")
}
