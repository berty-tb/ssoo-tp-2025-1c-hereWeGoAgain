package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func AgregarAColaNew(proceso structs.Proceso) {
	if len(ColaNew.Items) == 0 {
		if !SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
			SetNew(proceso)
			SetReady(proceso.PCB)
			log.Printf("## (%d) Pasa del estado NEW al estado READY", proceso.PCB.PID)
		} else {
			// esperar a que finalice el proceso actual para inicializar mas
			Queue(proceso) // lo agrego para que espere en la cola de new, entra primero no importa el algoritmo porque la cola está vacía
			SetNew(proceso)
		}
	} else {
		InsertarPorAlgoritmo(proceso)
		SetNew(proceso)
	}
}

func InsertarPorAlgoritmo(proceso structs.Proceso) {
	switch variables.KernelConfig.SchedulerAlgorithm {
	case "FIFO":
		Queue(proceso)
	case "PMCP":
		InsertarOrdenadoPorTamanio(proceso)
	default:
		log.Fatalf("Algoritmo de planificación no válido: %s", variables.KernelConfig.SchedulerAlgorithm)
	}
}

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

func FinalizarProceso(pid uint) {
	log.Printf("Iniciando finalización del proceso con PID: %d", pid)

	// TODO: informar y esperar confirmación de Memoria
	var confirmacion bool = true // Simulo la confirmación con esto por ahora, habria que implementar el envio a memoria
	if !confirmacion {
		log.Fatalf("Error: Memoria no confirmó la finalización del proceso con PID: %d", pid)
		return
	}
	log.Println("Memoria confirmó la finalización del proceso.")

	// acá elimino el PCB de la lista de procesos activos
	// igual da lo mismo, los PID no se repiten nunca
	for i, pcb := range variables.PCBsActivos {
		if pcb.PID == pid {
			variables.PCBsActivos = append(variables.PCBsActivos[:i], variables.PCBsActivos[i+1:]...)
			log.Printf("PCB del proceso con PID: %d liberado correctamente.", pid)
			break
		}
		log.Fatalf("No se encontró el proceso con PID: %d, no pudo eliminarse", pid)
	}

	if !IntentarInicializarDesdeColaSuspReady() {
		IntentarInicializarDesdeColaNew()
	}

	LoggearMetricasDeEstado(pid)

	log.Printf("Finalización del proceso con PID %d completada.", pid)
}

func IntentarInicializarDesdeColaNew() {
	for len(ColaNew.Items) > 0 {
		proceso, _ := DequeueNew()
		if !SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
			SetReady(proceso.PCB)
			log.Printf("## (%d) Pasa del estado NEW al estado READY", proceso.PCB.PID)
		} else {
			Queue(proceso) // Reinsertar en la cola si no hay espacio
			proceso.PCB.ME.TimesNew++
			log.Printf("## (%d) No hay espacio en memoria, se mantiene en NEW", proceso.PCB.PID)
			break
		}
	}
}

func IntentarInicializarDesdeColaSuspReady() bool {
	if len(ColaSuspReady.Items) > 0 {
		newProcess, _ := Dequeue(ColaSuspReady)
		//TODO: pedir a memoria que dessuspenda el proceso
		var confirmacion bool = true // Simulo la confirmación con esto por ahora, habria que implementar el envio a memoria
		if !confirmacion {
			log.Printf("Error: Memoria no confirmó la dessuspención del proceso con PID: %d", newProcess.PID)
			return false
		}
		SetReady(&newProcess)
		log.Printf("Proceso con PID %d movido de SUSP. READY a READY.", newProcess.PID)
		return true
	}
	return false
}

func LoggearMetricasDeEstado(pid uint) {
	for _, pcb := range variables.PCBsActivos {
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
