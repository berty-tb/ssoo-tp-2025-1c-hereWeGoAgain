package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func EnviarInterfazProceso(pid uint) {
	url := fmt.Sprintf("http://localhost:%v/procesos", variables.KernelConfig.PortCPU)

	proceso := variables.PCBAsociados[pid]
	
	interfaz_proceso := globals.InterfazProceso{
		PID: proceso.PID,
		PC:  proceso.PC,
	}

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
