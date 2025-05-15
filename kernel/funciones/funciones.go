package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
)

func SolicitarMemoria(pathProceso string, tamanioProceso uint, pid uint) (error bool) {
	url := fmt.Sprintf("http://%s:%d/process", variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory)

	requestBody := map[string]interface{}{
		"PID":     pid,
		"Path":    pathProceso,
		"Tamanio": tamanioProceso,
	}

	// Convertir el cuerpo a JSON
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		log.Fatalf("Error al codificar el cuerpo de la solicitud: %v", err)
	}

	// Crear la solicitud HTTP
	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Fatalf("Error al crear la solicitud HTTP: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// Enviar la solicitud
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error al enviar la solicitud HTTP: %v", err)
	}
	defer resp.Body.Close()

	// Leer la respuesta
	if resp.StatusCode == http.StatusOK {
		return false
	} else {
		return true
	}
}

func IOExiste(io string) bool {
	// verificar si el módulo de IO existe en el map de variables de kernel
	_, existe := variables.IOmodules[io]
	return existe
}

func LoggearMetricasDeEstado(pid uint) {
	for _, pcb := range variables.PCBAsociados {
		if pcb.PID == pid {
			log.Printf("## PID: %d - Métricas - NEW: %d; READY: %d; EXEC: %d; BLOCKED: %d; SUSP. READY: %d; SUSP. BLOCKED: %d; EXIT: %d",
				pcb.PID,
				pcb.ME.TimesNew,
				pcb.ME.TimesReady,
				pcb.ME.TimesExec,
				pcb.ME.TimesBlocked,
				pcb.ME.TimesSuspReady,
				pcb.ME.TimesSuspBlocked,
				pcb.ME.TimesExit,
			)
			return
		}
	}
	log.Printf("No se encontró un proceso activo con PID: %d", pid)
}

//TODO:
//esto estaba en planificar proceso, no sé dónde ponerlo así que lo dejo acá
/*// Intentar mover procesos de READY a EXEC (corto plazo)
// FIFO
	if len(cola.ColaReady.Items) != 0 {

		switch variables.KernelConfig.SchedulerAlgorithm {
		case "FIFO":
			proceso, ok := cola.Dequeue(cola.ColaReady)
			if ok {
				proceso.ME.TimesExec++ // Incrementar la métrica de estado EXEC
				cola.SetExec(proceso)
				log.Printf("## (%d) Pasa del estado READY al estado EXEC", proceso.PID)

				// Enviar el proceso a CPU
				interfazProceso := globals.InterfazProceso{
					PID: proceso.PID,
					PC:  proceso.PC,
				}
				EnviarInterfazProceso(interfazProceso)
			}

		case "SJF":
			// TODO: lógica algoritmo SJF
		case "SRT":
			// TODO: lógica algoritmo SRT
		default:
			log.Fatalf("Algoritmo de planificación no válido: %s", variables.KernelConfig.SchedulerAlgorithm)
		}
	}*/
