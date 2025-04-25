package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/FIFO"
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
}

func PlanificarProceso(pathProceso string, tamanioProceso uint) {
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

/*============Recibir información de IO desde Kernel============*/
func RecibirInfoIO(w http.ResponseWriter, r *http.Request) {
	var interfazConectada globals.InterfazIO

	err := json.NewDecoder(r.Body).Decode(&interfazConectada) // Convierte el JSON en una estructura de Go
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Error al decodificar la información de IO")
		return
	}

	// Verificar si el módulo IO ya está registrado
	if _, existe := variables.IOmodules[interfazConectada.Name]; existe {
		jsonR.RespondWithError(w, http.StatusConflict, "El módulo IO ya está registrado")
		log.Printf("El módulo IO '%s' ya está registrado", interfazConectada.Name)
		return
	}

	// Registrar el módulo IO
	variables.IOmodules[interfazConectada.Name] = interfazConectada
	variables.IOExecuting[interfazConectada.Name] = nil                // Inicialmente no hay procesos ejecutando
	variables.IOBlockedCola[interfazConectada.Name] = []*structs.PCB{} // Inicializar la cola de bloqueados

	log.Printf("Nombre: %s, IP: %s, Puerto: %d\n", interfazConectada.Name, interfazConectada.IP, interfazConectada.Puerto)
	fmt.Println("Map de interfaces conectadas: ", variables.IOmodules)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Interfaz IO " + interfazConectada.Name + " registrado correctamente")) // Respuesta al cliente
}

/*============Enviar solicitud a IO============*/
func EnviarSolicitudIO(modulo globals.InterfazIO, pid uint, tiempo int) {
	// Crear el cuerpo de la solicitud
	// (proceso que solicita operación IO + el tiempo que debe durar)
	body, err := json.Marshal(map[string]interface{}{ // interface{} representa cualquier tipo de dato
		"PID":  pid,
		"Time": tiempo,
	})

	if err != nil {
		log.Printf("Error al serializar la solicitud de IO: %s", err.Error())
		return
	}

	url := fmt.Sprintf("http://%s:%d/peticionIO", modulo.IP, modulo.Puerto)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Error al enviar la solicitud de IO %s: %s", modulo.Name, err.Error())
		return
	}

	defer resp.Body.Close() // Cerrar el cuerpo de la respuesta

	// Verificar código de respuesta del módulo IO
	if resp.StatusCode == http.StatusOK {
		log.Printf("Solicitud de IO enviada correctamente al módulo '%s'", modulo.Name)
	} else {
		log.Printf("Error al enviar la solicitud de IO al módulo '%s': %s", modulo.Name, resp.Status)
	}
}

/*============Recibir fin de IO============*/
func HandleFinIO(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PID int `json:"pid"` // pid del proceso que terminó su operación de IO
	}

	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Error al decodificar el cuerpo")
		log.Printf("Error al recibir fin de IO: %s", err.Error())
		return
	}

	log.Printf("Fin de IO recibido para PID: %d", body.PID)

	// Buscar la instancia IO que estaba ejecutando ese proceso
	var ioName string
	for name, proceso := range variables.IOExecuting { // recorre el mapa IOExecuting
		if proceso != nil && proceso.PID == uint(body.PID) {
			ioName = name
			break
		}
	}

	if ioName == "" {
		log.Printf("No se encontró la instancia IO para el PID %d", body.PID)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Actualizar métricas del proceso
	proceso := variables.IOExecuting[ioName]
	if proceso != nil {
		proceso.ME.TimesBlocked++
	}

	// Liberar proceso actual (deja la instancia disponible para nuevas solicitudes)
	variables.IOExecuting[ioName] = nil

	// Verificar si hay procesos en la cola de bloqueados
	if len(variables.IOBlockedCola[ioName]) > 0 {
		proceso = variables.IOBlockedCola[ioName][0]
		variables.IOBlockedCola[ioName] = variables.IOBlockedCola[ioName][1:] // Eliminar de la cola
		EnviarSolicitudIO(variables.IOmodules[ioName], proceso.PID, int(proceso.MT.TimeSpentBlocked))
		variables.IOExecuting[ioName] = proceso // Asignar el proceso a la instancia IO
		log.Printf("Proceso %d movido a ejecución en IO '%s'", proceso.PID, ioName)
	} else {
		log.Printf("No hay procesos en la cola de bloqueados para IO '%s'", ioName)
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Fin de IO procesado correctamente"))
}

/*============Desconectar IO============*/
func HandleDesconectarIO(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}

	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusBadRequest, "Error al decodificar el cuerpo")
		log.Printf("Error al recibir desconexión de IO: %s", err.Error())
		return
	}

	log.Printf("Desconexión de IO recibida para el módulo: %s", body.Name)

	// Mover el proceso en ejecución a EXIT
	if proceso := variables.IOExecuting[body.Name]; proceso != nil {
		cola.SetExit(*proceso)
		log.Printf("Proceso %d movido a EXIT por desconexión de IO '%s'", proceso.PID, body.Name)
	}

	// Procesos en BLOCKED -> EXIT
	for _, proceso := range variables.IOBlockedCola[body.Name] { // itera sobre la cola de bloqueados
		cola.SetExit(*proceso)
		log.Printf("Proceso %d movido a EXIT por desconexión de IO '%s'", proceso.PID, body.Name)
	}
	// Eliminar el módulo IO del mapa
	delete(variables.IOmodules, body.Name)
	delete(variables.IOExecuting, body.Name)
	delete(variables.IOBlockedCola, body.Name)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Desconexión de IO procesada correctamente"))
}
