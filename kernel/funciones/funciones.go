package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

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
	EsperarInicio()
}

func EsperarInicio() {
	fmt.Println("Presione Enter para iniciar")
	fmt.Scanln()
	fmt.Println("Inicialización exitosa")
}

// ORIGINAL
/*func PlanificarProceso(pathProceso string, tamanioProceso uint) {
	// esto lo tomo como que llega un proceso a la cola de NEW
	var newPCB structs.PCB
	newPCB.PID = variables.PIDLibre
	variables.PIDLibre++

	// Incrementar la métrica de estado NEW
	newPCB.ME.TimesNew++

	// Si la cola NEW está vacía, se intenta mover directamente a READY (largo plazo)
	// agregué logs obligatorios
	if len(cola.ColaNew.Items) == 0 {
		err := SolicitarMemoria(pathProceso, tamanioProceso, newPCB.PID)
		if !err {
			// Incrementar la métrica de estado READY
			newPCB.ME.TimesReady++
			cola.SetReady(newPCB)
			log.Printf("## (%d) Pasa del estado NEW al estado READY", newPCB.PID)
		} else {
			// esperar a que finalice el proceso actual para inicializar mas
			cola.Queue(newPCB) // lo agrego para que espere en la cola de new
			log.Printf("## (%d) Se crea el proceso - Estado: NEW", newPCB.PID)
		}
		// Si la cola NO está vacía, se planifica con el algoritmo correspondiente
		// FIFO o PMCP ??
	} else {
		switch variables.KernelConfig.SchedulerAlgorithm {
		case "FIFO":
			FIFO.Planificar(newPCB)
		case "PCMP":
			// TODO: lógica algoritmo PCMP
		default:
			log.Fatalf("Algoritmo de planificación no válido: %s", variables.KernelConfig.SchedulerAlgorithm)
		}

	}


	// Intentar mover procesos de READY a EXEC (corto plazo)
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
	}
}*/

// REFACTOR (work in progress)
func PlanificarProceso(pathProceso string, tamanioProceso uint) {
	AgregarAColaNew(pathProceso, tamanioProceso)
}

func AgregarAColaNew(pathProceso string, tamanioProceso uint) {
	newPCB := structs.PCB{
		PID: variables.PIDLibre,
		PC:  0,
		ME:  structs.MetricasEstado{},
		MT:  structs.MetricasTemporales{},
	}
	proceso := structs.Proceso{
		PCB:  newPCB,
		Path: pathProceso,
		Size: tamanioProceso,
	}
	variables.PIDLibre++
	newPCB.ME.TimesNew++
	if len(cola.ColaNew.Items) == 0 {
		if !SolicitarMemoria(pathProceso, tamanioProceso, newPCB.PID) {
			newPCB.ME.TimesReady++
			cola.SetReady(proceso.PCB)
			log.Printf("## (%d) Pasa del estado NEW al estado READY", newPCB.PID)
		} else {
			cola.Queue(proceso)
			log.Printf("## (%d) Se crea el proceso - Estado: NEW", newPCB.PID)
		}
	} else {
		// Insertar en la cola según el algoritmo configurado
		switch variables.KernelConfig.SchedulerAlgorithm {
		case "FIFO":
			cola.Queue(proceso)
		case "PCMP":
			// TODO
			// cola.InsertarOrdenadoPorTamanio(newPCB, tamanioProceso)
		default:
			log.Fatalf("Algoritmo de planificación no válido: %s", variables.KernelConfig.SchedulerAlgorithm)
		}
		log.Printf("## (%d) Se agrega a la cola NEW", newPCB.PID)
	}
}

func IntentarInicializarDesdeColaNew() {
	for len(cola.ColaNew.Items) > 0 {
		proceso, _ := cola.DequeueNew()
		if !SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
			proceso.PCB.ME.TimesReady++
			cola.SetReady(proceso.PCB)
			log.Printf("## (%d) Pasa del estado NEW al estado READY", proceso.PCB.PID)
		} else {
			cola.Queue(proceso) // Reinsertar en la cola si no hay espacio
			log.Printf("## (%d) No hay espacio en memoria, se mantiene en NEW", proceso.PCB.PID)
			break
		}
	}
}

// FIN REFACTOR (work in progress)
// TODO
// rever struct de proceso, agregarle el tamanio y el path? o mapear por el PID?
// agregar PCMP para planificar y evitar el switch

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

	log.Printf("Kernel - CPU `%s` conectada desde IP: %s, Puerto: %d", interfaz.ID, interfaz.IP, interfaz.Puerto)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Handshake con CPU recibido correctamente"))
}

func EnviarInterfazProceso(interfaz_proceso globals.InterfazProceso) {
	url := fmt.Sprintf("http://localhost:%v/procesos", variables.KernelConfig.PortCPU)

	bodyBytes, err := json.Marshal(interfaz_proceso)
	if err != nil {
		log.Fatalf("Error al serializar la interfaz del proceso")
	}
	// Agregué bucle para reintentar la conexión por si CPU no está disponible aún
	for i := 0; i < 5; i++ {
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(bodyBytes))
		if err != nil {
			log.Printf("Error al crear la request: %v", err)
			time.Sleep(2 * time.Second) // Esperar antes de reintentar
			continue
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := variables.KernelClient.Do(req)
		if err != nil {
			log.Printf("Reintento %d: Error al hacer la request: %v", i+1, err)
			time.Sleep(2 * time.Second) // Esperar antes de reintentar
			continue
		}

		if resp.StatusCode == http.StatusOK {
			log.Printf("Proceso enviado exitosamente a la CPU")
			return
		} else {
			log.Printf("Reintento %d: Error en la respuesta de la request: %v", i+1, resp.StatusCode)
			time.Sleep(2 * time.Second) // Esperar antes de reintentar
		}
	}

	log.Fatalf("No se pudo enviar el proceso a la CPU después de varios intentos")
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
			newProcess, _ := cola.DequeueNew()
			cola.SetReady(newProcess.PCB)
			// TODO
			// cómo podría llamar a PlanificarProceso?
			// PlanificarProceso(newProcess path, newProcess tamanio) de dónde saco esa info?
			// capaz tendría que guardarla antes, por algo están en new o en suspready
		}
		//loggear metricas de estado
	}
}
