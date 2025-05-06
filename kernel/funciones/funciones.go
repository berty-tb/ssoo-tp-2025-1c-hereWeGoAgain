package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/kernel/FIFO"
	"github.com/sisoputnfrba/tp-golang/kernel/PMCP"
	"github.com/sisoputnfrba/tp-golang/kernel/cola"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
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

func AgregarAColaNew(proceso structs.Proceso) {
	if len(cola.ColaNew.Items) == 0 {
		if !SolicitarMemoria(proceso.Path, proceso.Size, proceso.PCB.PID) {
			proceso.PCB.ME.TimesReady++
			cola.SetReady(proceso.PCB)
			log.Printf("## (%d) Se crea el proceso - Estado: NEW", proceso.PCB.PID)
			log.Printf("## (%d) Pasa del estado NEW al estado READY", proceso.PCB.PID)
		} else {
			// esperar a que finalice el proceso actual para inicializar mas
			cola.Queue(proceso) // lo agrego para que espere en la cola de new, entra primero no importa el algoritmo porque la cola está vacía
			log.Printf("## (%d) Se crea el proceso - Estado: NEW", proceso.PCB.PID)
		}
	} else {
		InsertarPorAlgoritmo(proceso)
		log.Printf("## (%d) Se crea el proceso - Estado: NEW", proceso.PCB.PID)
	}
	proceso.PCB.ME.TimesNew++
}

func InsertarPorAlgoritmo(proceso structs.Proceso) {
	switch variables.KernelConfig.SchedulerAlgorithm {
	case "FIFO":
		cola.Queue(proceso)
	case "PMCP":
		PMCP.InsertarOrdenadoPorTamanio(proceso)
	default:
		log.Fatalf("Algoritmo de planificación no válido: %s", variables.KernelConfig.SchedulerAlgorithm)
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

	// Chequear posibles problemas de sincronización al utilizar el map en
	// donde el Kernel almacena las instancias de CPU conectadas

	variables.InstanciasCPU[interfaz.ID] = globals.InterfazCPU{
		ID:     interfaz.ID,
		IP:     interfaz.IP,
		Puerto: interfaz.Puerto,
	}

	log.Printf("Kernel - CPU `%s` conectada desde IP: %s, Puerto: %d", interfaz.ID, interfaz.IP, interfaz.Puerto)
	log.Printf("Instancias de CPU actualizadas: %+v", variables.InstanciasCPU)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Handshake con CPU recibido correctamente"))
}

func EnviarInterfazProceso(interfaz_proceso globals.InterfazProceso, id_cpu string) {
	// Creación de la URL
	puerto_cpu := variables.InstanciasCPU[id_cpu].Puerto
	ip_cpu := variables.InstanciasCPU[id_cpu].IP
	url := fmt.Sprintf("http://%v:%v/procesos", ip_cpu, puerto_cpu)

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
		log.Fatalf("Error al hacer la request!!!!")
	}

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Error en la respuesta de la request: %v", resp.StatusCode)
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

func IOExiste(io string) bool {
	// verificar si el módulo de IO existe en el map de variables de kernel
	_, existe := variables.IOmodules[io]
	return existe
	// TODO
}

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
