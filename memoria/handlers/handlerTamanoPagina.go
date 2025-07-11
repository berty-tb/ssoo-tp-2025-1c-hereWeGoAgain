package handlers

import (
	"encoding/json"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"net/http"
)

func HandlerTamanoPagina(w http.ResponseWriter, r *http.Request) {
	respuesta := map[string]int{
		"tamanoPagina": variables.MemoryConfig.PageSize,
	}

	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(respuesta)
	if err != nil {
		return
	}
}
