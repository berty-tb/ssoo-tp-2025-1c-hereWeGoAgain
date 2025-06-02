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
	var interfazConectada globals.InterfazIO

	err := json.NewDecoder(r.Body).Decode(&interfazConectada)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Error al decodificar la información de IO")
		return
	}

	if interfazConectada.Name == "" || interfazConectada.IP == "" || interfazConectada.Puerto <= 0 {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Campos inválidos en la información de IO")
		log.Printf("Intento de registrar IO con campos inválidos: %+v", interfazConectada)
		return
	}

	variables.IoMutex.Lock()
	defer variables.IoMutex.Unlock()

	if _, existe := variables.IOs[interfazConectada.Name]; existe {
		jsonR.RespondWithError(w, http.StatusConflict, "El módulo IO ya está registrado")
		log.Printf("El módulo IO '%s' ya está registrado", interfazConectada.Name)
		return
	}

	interfazConectada.Libre = true
	interfazConectada.ProcesoEnIO = nil
	interfazConectada.Cola = []*globals.EntradaColaIO{}

	variables.IOs[interfazConectada.Name] = &interfazConectada

	log.Printf("Nombre: %s, IP: %s, Puerto: %d\n", interfazConectada.Name, interfazConectada.IP, interfazConectada.Puerto)
	log.Printf("Map de interfaces conectadas: %+v", variables.IOs)

	jsonR.RespondWithJSON(w, http.StatusOK, map[string]string{"message": "Módulo IO registrado correctamente"})
}
