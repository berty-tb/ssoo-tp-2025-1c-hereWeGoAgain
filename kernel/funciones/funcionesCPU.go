package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"log"
	"log/slog"
	"net/http"
)

func EnviarInterfazProceso(cpuID string, pid uint) {
	slog.Debug("quiero el cpu mutex para el cpu %s", cpuID)
	variables.CPUmutexes[cpuID].Lock()
	slog.Debug("tomo el cpu mutex para el cpu %s", cpuID)
	cpu, ok := variables.InstanciasCPU[cpuID]
	variables.CPUmutexes[cpuID].Unlock()
	slog.Debug("libero el cpu mutex para el cpu %s", cpuID)
	if !ok {
		log.Fatalf("No se encontró la instancia de CPU con ID %s", cpuID)
	}

	url := fmt.Sprintf("http://%s:%d/procesos", cpu.IP, cpu.Puerto)

	slog.Debug("quiero el pcb mutex")
	variables.PCBmutex.Lock()
	slog.Debug("tomo el pcb mutex")
	proceso := variables.PCBAsociados[pid]
	variables.PCBmutex.Unlock()
	slog.Debug("libero el pcb mutex")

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

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Error en la respuesta de la CPU %s: %v", cpuID, resp.StatusCode)
	}
}

func EnviarInterrupcion(cpuID string) {
	slog.Debug("quiero el cpu mutex para el cpu %s", cpuID)
	variables.CPUmutexes[cpuID].Lock()
	slog.Debug("tomo el cpu mutex para el cpu %s", cpuID)
	cpu := variables.InstanciasCPU[cpuID]
	variables.CPUmutexes[cpuID].Unlock()
	slog.Debug("libero el cpu mutex para el cpu %s", cpuID)
	url := fmt.Sprintf("http://%s:%d/interrupcion", cpu.IP, cpu.Puerto)

	resp, err := http.Post(url, "", nil)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al enviar interrupción a la CPU %s: %v", cpuID, err))
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		slog.Error(fmt.Sprintf("Error al enviar interrupción a la CPU %s: %s", cpuID, resp.Status))
		return
	}
}
