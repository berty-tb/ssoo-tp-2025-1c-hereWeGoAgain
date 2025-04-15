package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/kernel/FIFO"
	"github.com/sisoputnfrba/tp-golang/kernel/cola"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func VerificarEIniciar() {
	// Verificar si se pasaron argumentos
	if len(os.Args) < 2 {
		fmt.Println("Debe pasar 2 argumentos para el inicio de este módulo. Uso: ./programa <argumento1> <argumento2>")
		log.Fatal("Faltan argumentos")
	}
}

func PlanificarProceso(pathProceso string, tamanioProceso uint) {
	// esto lo tomo como que llega un proceso a la cola de NEW
	var newPCB structs.PCB
	newPCB.PID = variables.PIDLibre
	variables.PIDLibre++
	if len(cola.ColaNew.Items) == 0 {
		err := SolicitarMemoria(pathProceso, tamanioProceso, newPCB.PID)
		if !err {
			cola.SetReady(newPCB)
		} else {
			// esperar a que finalice el proceso actual para inicializar mas
			cola.Queue(newPCB) // lo agrego para que espere en la cola de new
		}
	} else {
		switch variables.KernelConfig.SchedulerAlgorithm {
		case "FIFO":
			FIFO.Planificar(newPCB)
		case "SJF":
			// TODO
		case "SRT":
			// TODO
		default:
			log.Fatalf("Algoritmo de planificación no válido: %s", variables.KernelConfig.SchedulerAlgorithm)
		}
	}
}

func SolicitarMemoria(pathProceso string, tamanioProceso uint, pid uint) (error bool) {
	// URL del endpoint
	url := fmt.Sprintf("http://%s:%d/process", variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory)

	// Crear el cuerpo de la solicitud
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

func RecibirInterfazCPU(w http.ResponseWriter, r *http.Request) {
	var interfaz globals.InterfazCPU
	err := json.NewDecoder(r.Body).Decode(&interfaz)
	if err != nil {
		http.Error(w, "Error al decodificar el body", http.StatusBadRequest)
		return
	}

	log.Printf("Kernel - CPU conectada desde IP: %s, Puerto: %d", interfaz.IP, interfaz.Puerto)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Handshake con CPU recibido correctamente"))
}

func EnviarInterfazProceso(interfaz_proceso globals.InterfazProceso) {
	// Creación de la URL
	url := fmt.Sprintf("http://localhost:%v/procesos", variables.KernelConfig.PortCPU)

	// Serialización de la interfaz
	bodyBytes, err := json.Marshal(interfaz_proceso)
	if err != nil {
		log.Fatalf("Error al serializar la interfaz del proceso")
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Fatalf("Error al crear la request")
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := variables.KernelClient.Do(req)
	if err != nil {
		log.Fatalf("Error al hacer la request")
	}

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Error en la respuesta de la request: %v", resp.StatusCode)
	}
}

func FinalizarProceso(pid uint) {
	globals.EnviarMensaje(variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory, "FinalizarProceso") // avisar a memoria
	var confirmacion bool
	var procesoEliminado bool //esto lo llena la memoria cuando responde
	if confirmacion {
		// Liberar PCB asociado
		for i, pcb := range variables.PCBsActivos {
			if pcb.PID == pid {
				variables.PCBsActivos = append(variables.PCBsActivos[:i], variables.PCBsActivos[i+1:]...)
				procesoEliminado = true
				break
			}
		}
		if !procesoEliminado {
			log.Fatalf("No se encontró el proceso con PID %d, no pudo eliminarse", pid)
		}
		if len(cola.ColaSuspReady.Items) != 0 {
			newProcess, _ := cola.Dequeue(cola.ColaSuspReady)
			cola.SetReady(newProcess)
			// TODO
			// cómo podría llamar a PlanificarProceso?
			// PlanificarProceso(newProcess path, newProcess tamanio) de dónde saco esa info?
			// capaz tendría que guardarla antes, por algo están en new o en suspready
		}
		if len(cola.ColaNew.Items) != 0 {
			newProcess, _ := cola.Dequeue(cola.ColaNew)
			cola.SetReady(newProcess)
			// TODO
			// cómo podría llamar a PlanificarProceso?
			// PlanificarProceso(newProcess path, newProcess tamanio) de dónde saco esa info?
			// capaz tendría que guardarla antes, por algo están en new o en suspready
		}
		//loggear metricas de estado
	}
}
