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

// /*============Recibir fin de IO desde Kernel============*/
//Esta funcioon deberia ser algo asi, pero falta implementar todo Kernel, de momento la dejo comentada.....
// func HandleFinIO(w http.ResponseWriter, r *http.Request) {
// 	var body struct {
// 		PID int `json:"pid"`
// 	}

// 	err := json.NewDecoder(r.Body).Decode(&body)
// 	if err != nil {
// 		http.Error(w, "Error al decodificar el cuerpo", http.StatusBadRequest)
// 		log.Printf("Error al recibir fin de IO: %s", err.Error())
// 		return
// 	}

// 	log.Printf("🔔 Fin de IO recibido para PID: %d", body.PID)

// 	// Buscar el proceso en la cola de bloqueados
// 	proceso, existe := ColaBlocked[body.PID]
// 	if !exists {
// 		log.Printf("❌ PID %d no se encontraba en cola de bloqueados", body.PID)
// 		w.WriteHeader(http.StatusNotFound)
// 		return
// 	}

// 	// Eliminar de bloqueados
// 	delete(ColaBlocked, body.PID)

// 	// Mover a la cola de listos
// 	ColaReady <- proceso

// 	log.Printf("✅ PID %d movido a READY", body.PID)
// 	w.WriteHeader(http.StatusOK)
// }

func HandleFinIO(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PID int `json:"pid"`
	}

	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, "Error al decodificar el cuerpo", http.StatusBadRequest)
		log.Printf("Error al recibir fin de IO: %s", err.Error())
		return
	}

	log.Printf("🔔 Fin de IO recibido para PID: %d", body.PID)

	// Aquí puedes implementar la lógica para manejar el fin de IO
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Fin de IO procesado correctamente"))
}
