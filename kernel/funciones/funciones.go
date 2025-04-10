package funciones

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

/*============Recibir información de IO desde Kernel============*/
func RecibirInfoIO(w http.ResponseWriter, r *http.Request) {
	// Se verifica que el método sea POST (datos en el body)
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed) // Error 405
		return
	}

	var infoIO globals.IO
	err := json.NewDecoder(r.Body).Decode(&infoIO) // Convierte el JSON en una estructura de Go
	if err != nil {
		http.Error(w, "Error al decodificar la información de IO", http.StatusBadRequest)
		log.Printf("Error al decodificar información de IO: %s", err.Error())
		return
	}
	// Se loguea la información recibida
	log.Printf("Información desde IO recibida: %+v", infoIO)

	// Responde con OK
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Nombre, puerto y ip de IO recibidos"))
}
