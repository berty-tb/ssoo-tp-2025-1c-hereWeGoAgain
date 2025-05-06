package cicloInstruccion

import (
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"log"
	"net/http"
)

// Fetch Envia una solicitud a memoria para recibir la siguiente instuccion
func Fetch(interfazProceso globals.InterfazProceso) (globals.RespuestaInstruccion, error) {
	// Crear la URL
	url := fmt.Sprintf("http://%s:%d/instrucciones?PID=%d&PC=%d",
		variables.CPUConfig.IpMemory,
		variables.CPUConfig.PortMemory,
		interfazProceso.PID,
		interfazProceso.PC,
	)

	// Creación de la request GET
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatalf("Error al crear la request de instrucción: %s", err.Error())
	}

	req.Header.Set("Content-Type", "application/json")

	// Envío de la request
	resp, err := variables.CPUClient.Do(req)
	if err != nil {
		log.Fatalf("Error al hacer la request a Memoria: %s", err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Respuesta inválida de Memoria: %v", resp.StatusCode)
	}

	// Decodificación de la respuesta
	var instruccion globals.RespuestaInstruccion
	err = json.NewDecoder(resp.Body).Decode(&instruccion)
	if err != nil {
		log.Fatalf("Error al decodificar la respuesta de Memoria: %s", err.Error())
	}

	log.Printf("## PID: <%d> - FETCH - Program Counter: <%d>", instruccion.InterfazProceso.PID, instruccion.InterfazProceso.PC)

	return instruccion, nil
}
