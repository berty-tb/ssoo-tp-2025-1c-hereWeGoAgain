package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func VerificarEIniciar() {
	// Verificar si se pasaron argumentos
	if len(os.Args) < 2 {
		fmt.Println("Debe pasar 2 argumentos para el inicio de este módulo. Uso: ./programa <argumento1> <argumento2>")
		log.Fatal("Faltan argumentos")
	}
}

func PlanificarProceso(pathProceso string, tamanioProceso uint, schedulerAlgorithm string) {
	fmt.Printf("Planificando el archivo de procesos: %s con tamaño %d usando el algoritmo %s\n", pathProceso, tamanioProceso, schedulerAlgorithm)
	switch schedulerAlgorithm {
	case "FIFO":
		// TODO
	case "SJF":
		// TODO
	case "SRT":
		// TODO
	}
}

func SolicitarMemoria(pathProceso string, tamanioProceso uint, pid uint) {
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
		fmt.Println("Solicitud exitosa")
	} else {
		fmt.Printf("Error en la solicitud: Código de estado %d\n", resp.StatusCode)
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
