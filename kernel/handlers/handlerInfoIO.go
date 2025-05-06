package handlers

import (
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
	"log"
	"net/http"
)

func HandleInfoIO(w http.ResponseWriter, r *http.Request) {
	var interfazConectada globals.InterfazIO

	err := json.NewDecoder(r.Body).Decode(&interfazConectada)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Error al decodificar la información de IO")
		return
	}

	if _, existe := variables.IOmodules[interfazConectada.Name]; existe {
		jsonR.RespondWithError(w, http.StatusConflict, "El módulo IO ya está registrado")
		log.Printf("El módulo IO '%s' ya está registrado", interfazConectada.Name)
		return
	}

	variables.IOmodules[interfazConectada.Name] = interfazConectada
	variables.IOExecuting[interfazConectada.Name] = nil
	variables.IOBlockedCola[interfazConectada.Name] = []*structs.PCB{}

	log.Printf("Nombre: %s, IP: %s, Puerto: %d\n", interfazConectada.Name, interfazConectada.IP, interfazConectada.Puerto)
	fmt.Println("Map de interfaces conectadas: ", variables.IOmodules)

	jsonR.RespondWithJSON(w, http.StatusOK, "Módulo IO registrado correctamente")
}
