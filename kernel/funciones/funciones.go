package funciones

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

/*============Recibir información de IO desde Kernel============*/
func RecibirInfoIO(w http.ResponseWriter, r *http.Request) {
	var interfazConectada globals.InterfazIO

	err := json.NewDecoder(r.Body).Decode(&interfazConectada) // Convierte el JSON en una estructura de Go
	if err != nil {
		//jsonR.respondWithError(w, http.StatusBadRequest, "Error al decodificar la información de IO")
		http.Error(w, "Error al decodificar la información de IO", http.StatusBadRequest)
		log.Printf("Error al decodificar información de IO: %s", err.Error()) //Cuando hagamos merch, sacar esto y poner respondWithError
		return
	}

	// Registrar el módulo IO
	variables.IOmodules[interfazConectada.Name] = interfazConectada
	log.Printf("Nombre: %s, IP: %s, Puerto: %d\n", interfazConectada.Name, interfazConectada.IP, interfazConectada.Puerto)

	fmt.Println("Map de interfaces conectadas: ", variables.IOmodules)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Interfaz IO " + interfazConectada.Name + " registrado correctamente")) // Respuesta al cliente
}
