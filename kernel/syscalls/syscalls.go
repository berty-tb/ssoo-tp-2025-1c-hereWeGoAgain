package syscalls

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/cola"
	"github.com/sisoputnfrba/tp-golang/kernel/handlerIO"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func INIT_PROC(path string, size uint) structs.Proceso {
	newPCB := structs.PCB{
		PID: variables.PIDLibre,
		PC:  0,
		ME:  structs.MetricasEstado{},
		MT:  structs.MetricasTemporales{},
	}
	proceso := structs.Proceso{
		PCB:  newPCB,
		Path: path,
		Size: size,
	}
	variables.PIDLibre++
	return proceso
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

func IO(io string, useTime uint, proceso *structs.PCB) {
	if !ioExiste(io) {
		log.Printf("El módulo de IO %s no existe. Enviando proceso %d a EXIT", io, proceso.PID)
		cola.SetExit(*proceso) // mueve el proceso al estado EXIT
		return
	}

	// Verificar si el módulo IO está ocupado
	if variables.IOExecuting[io] != nil {
		log.Printf("El módulo de IO %s está ocupado. Enviando proceso %d a BLOCKED", io, proceso.PID)
		// Agregar el proceso a la cola de bloqueados del módulo IO
		variables.IOBlockedCola[io] = append(variables.IOBlockedCola[io], proceso)
		cola.SetBlocked(*proceso) // mueve el proceso al estado BLOCKED
		return
	}

	// Enviar solucitud a IO
	handlerIO.EnviarSolicitudIO(variables.IOmodules[io], proceso.PID, int(useTime))

	variables.IOExecuting[io] = proceso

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
	// verificar si el módulo de IO existe en el map de variables de kernel
	_, existe := variables.IOmodules[io]
	return existe
	// TODO
}
