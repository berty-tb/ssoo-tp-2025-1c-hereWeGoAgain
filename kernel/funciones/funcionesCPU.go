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

func EnviarInterfazProceso(cpuID string, pid uint) {
	variables.CPUmutexes[cpuID].Lock()
	cpu, ok := variables.InstanciasCPU[cpuID]
	variables.CPUmutexes[cpuID].Unlock()
	if !ok {
		log.Fatalf("No se encontró la instancia de CPU con ID %s", cpuID)
	}

	url := fmt.Sprintf("http://%s:%d/procesos", cpu.IP, cpu.Puerto)

	proceso := variables.PCBAsociados[pid]

	interfazProceso := globals.InterfazProceso{
		PID: proceso.PID,
		PC:  proceso.PC,
	}

	bodyBytes, err := json.Marshal(interfazProceso)
	if err != nil {
		log.Fatalf("Error al serializar la interfaz del proceso: %v", err)
	}
	for i := 0; i < 5; i++ {
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(bodyBytes))
		if err != nil {
			log.Printf("Error al crear la request: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := variables.KernelClient.Do(req)
		if err != nil {
			log.Printf("Reintento %d: Error al hacer la request: %v", i+1, err)
			time.Sleep(2 * time.Second)
			continue
		}

		if resp.StatusCode == http.StatusOK {
			log.Printf("Proceso enviado exitosamente a la CPU %s", cpuID)
			resp.Body.Close()
			return
		} else {
			log.Printf("Reintento %d: Error en la respuesta de la CPU %s: %v", i+1, cpuID, resp.StatusCode)
			resp.Body.Close()
			time.Sleep(2 * time.Second)
		}
	}

	log.Fatalf("No se pudo enviar el proceso a la CPU %s después de varios intentos", cpuID)
}

func EnviarInterrupcion(cpuID string) {
	variables.CPUmutexes[cpuID].Lock()
	cpu := variables.InstanciasCPU[cpuID]
	variables.CPUmutexes[cpuID].Unlock()
	url := fmt.Sprintf("http://%s:%d/interrupcion", cpu.IP, cpu.Puerto)

	resp, err := http.Post(url, "", nil)
	if err != nil {
		log.Printf("Error al enviar interrupción a la CPU %s: %v", cpuID, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("Error al enviar interrupción a la CPU %s: %s", cpuID, resp.Status)
		return
	}
	log.Printf("Interrupción enviada a la CPU %s", cpuID)
}
