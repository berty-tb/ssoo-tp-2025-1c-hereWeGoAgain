package syscalls

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/cola"
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func INIT_PROC(archivoPseudocodigo string, tamanioProceso uint) {
	var newPCB structs.PCB
	newPCB.PID = variables.PIDLibre
	variables.PIDLibre++
	funciones.SolicitarMemoria(archivoPseudocodigo, tamanioProceso, newPCB.PID)
	cola.Queue(newPCB)
}

func DUMP_MEMORY(pcb structs.PCB) {
	SolicitarDumpMemoria(pcb.PID)
	// TODO
	// manejar rta de memoria
	// en caso de error:
	cola.SetExit(pcb)
	// en caso contrario:
	cola.SetReady(pcb)
}

func IO(io string, useTime uint) {
	if !ioExiste(io) {
		log.Println("El módulo de IO no existe")
		// TODO
		// enviar proceso solicitante a exit
		return
	}
	// TODO
	// preguntar por manejo de cola de bloqueados de la io solicitada
	// y cómo manejar mensajes y avisos de IO para invocar esto
}

func SolicitarDumpMemoria(pid uint) error {
	requestBody := map[string]interface{}{
		"PID": pid,
	}
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("error al codificar el cuerpo de la solicitud: %v", err)
	}
	resp, err := http.Post("http://127.0.0.1:8002/dump", "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("error al enviar la solicitud HTTP: %v", err)
	}
	defer resp.Body.Close()
	// Verificar el código de respuesta
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("el módulo de memoria devolvió un código de estado no exitoso: %d", resp.StatusCode)
	}
	return nil
}
func ioExiste(io string) bool {
	// TODO
	// verificar si el módulo de IO existe en el map de variables de kernel
	return true
}
