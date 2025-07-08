package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
)

func SolicitarMemoria(pathProceso string, tamanioProceso uint, pid uint) (ok bool) {
	url := fmt.Sprintf("http://%s:%d/process", variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory)

	requestBody := map[string]interface{}{
		"PID":     pid,
		"Path":    pathProceso,
		"Tamanio": tamanioProceso,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		log.Fatalf("Error al codificar el cuerpo de la solicitud: %v", err)
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Fatalf("Error al crear la solicitud HTTP: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error al enviar la solicitud HTTP: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return true
	} else {
		return false
	}
}

func FinalizarEnMemoria(pid uint) (error bool) {
	url := fmt.Sprintf("http://%s:%d/finalizarProceso?PID=%d", variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory, pid)

	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		log.Fatalf("Error al enviar la solicitud HTTP: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return true
	} else {
		return false
	}
}

func LoggearMetricasDeEstado(pid uint) {
	variables.PCBmutex.Lock()
	defer variables.PCBmutex.Unlock()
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
