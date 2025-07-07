package handlers

import (
	"encoding/json"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
)

func HandleConexionIO(w http.ResponseWriter, r *http.Request) {
	var nuevaInstancia globals.BasicInterfazIO

	err := json.NewDecoder(r.Body).Decode(&nuevaInstancia)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Error al decodificar la información de IO")
		return
	}

	if nuevaInstancia.Name == "" || nuevaInstancia.IP == "" || nuevaInstancia.Puerto <= 0 {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Campos inválidos en la información de IO")
		log.Printf("Intento de registrar IO con campos inválidos: %+v", nuevaInstancia)
		return
	}

	instancia := &globals.InstanciaIO{
		IP:          nuevaInstancia.IP,
		Puerto:      nuevaInstancia.Puerto,
		Libre:       true,
		Conectada:   true,
		ProcesoEnIO: nil,
	}

	variables.IoMutex.Lock()
	recurso, existe := variables.IOs[nuevaInstancia.Name]
	if existe {
		recurso.Instancias = append(recurso.Instancias, instancia)
	} else {
		variables.IOs[nuevaInstancia.Name] = &globals.RecursoIO{
			Nombre:     nuevaInstancia.Name,
			Cola:       []*globals.EntradaColaIO{},
			Instancias: []*globals.InstanciaIO{instancia},
		}
	}
	variables.IoMutex.Unlock()

	log.Printf("Nueva instancia IO '%s' registrada. IP: %s, Puerto: %d", nuevaInstancia.Name, nuevaInstancia.IP, nuevaInstancia.Puerto)
	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"message": "Módulo IO registrado correctamente"})
}
