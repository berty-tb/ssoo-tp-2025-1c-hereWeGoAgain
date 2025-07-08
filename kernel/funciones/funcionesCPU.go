package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"log"
	"net/http"
)

func EnviarInterfazProceso(cpuID string, pid uint) {
	variables.CPUmutexes[cpuID].Lock()
	cpu, ok := variables.InstanciasCPU[cpuID]
	variables.CPUmutexes[cpuID].Unlock()
	if !ok {
		log.Fatalf("No se encontró la instancia de CPU con ID %s", cpuID)
	}

	url := fmt.Sprintf("http://%s:%d/procesos", cpu.IP, cpu.Puerto)

	variables.PCBmutex.Lock()
	proceso := variables.PCBAsociados[pid]
	variables.PCBmutex.Unlock()

	interfazProceso := globals.InterfazProceso{
		PID: proceso.PID,
		PC:  proceso.PC,
	}

	bodyBytes, err := json.Marshal(interfazProceso)
	if err != nil {
		log.Fatalf("Error al serializar la interfaz del proceso: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Fatalf("Error al crear la request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := variables.KernelClient.Do(req)
	if err != nil {
		log.Fatalf("Error al hacer la request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		log.Printf("Proceso enviado exitosamente a la CPU %s", cpuID)
	} else {
		log.Fatalf("Error en la respuesta de la CPU %s: %v", cpuID, resp.StatusCode)
	}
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
