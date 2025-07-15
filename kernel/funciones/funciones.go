package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/utils/structs"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
)

func SolicitarMemoria(pathProceso string, tamanioProceso uint, pid uint) (ok bool) {
	url := fmt.Sprintf("http://%s:%d/process", variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory)

	requestBody := map[string]interface{}{
		"PID":  pid,
		"Path": pathProceso,
		"Size": tamanioProceso,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		log.Fatalf("Error al codificar el cuerpo de la solicitud: %v", err)
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Fatalf("Error al crear la solicitud HTTP: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error al enviar la solicitud HTTP: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return true
	} else {
		return false
	}
}

func FinalizarEnMemoria(pid uint) (error bool) {
	url := fmt.Sprintf("http://%s:%d/finalizarProceso?PID=%d", variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory, pid)

	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		log.Fatalf("Error al enviar la solicitud HTTP: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return true
	} else {
		return false
	}
}

func LoggearMetricasDeEstado(pid uint) {
	slog.Debug("quiero pcb mutex")
	variables.PCBmutex.Lock()
	slog.Debug("tomo pcb mutex")
	defer slog.Debug("libero pcb mutex")
	defer variables.PCBmutex.Unlock()
	pcb, ok := variables.PCBAsociados[pid]
	if !ok {
		slog.Error(fmt.Sprintf("No se encontró un proceso activo con PID: %d", pid))
		return
	}
	slog.Info(fmt.Sprintf("## (%d) - Métricas de estado: NEW (%d) (%.2f ms), READY (%d) (%.2f ms), EXEC (%d) (%.2f ms), BLOCKED (%d) (%.2f ms), SUSP. READY (%d) (%.2f ms), SUSP. BLOCKED (%d) (%.2f ms), EXIT (%d) (%.2f ms)",
		pcb.PID,
		pcb.ME.TimesNew, pcb.MT.TimeSpentNew,
		pcb.ME.TimesReady, pcb.MT.TimeSpentReady,
		pcb.ME.TimesExec, pcb.MT.TimeSpentExec,
		pcb.ME.TimesBlocked, pcb.MT.TimeSpentBlocked,
		pcb.ME.TimesSuspReady, pcb.MT.TimeSpentSuspReady,
		pcb.ME.TimesSuspBlocked, pcb.MT.TimeSpentSuspBlocked,
		pcb.ME.TimesExit, pcb.MT.TimeSpentExit,
	))
}

func AlgoritmoColaReady() func(a, b *structs.PCB) bool {
	switch variables.KernelConfig.SchedulerAlgorithm {
	case "FIFO":
		return nil // cambié a nil para probar
	case "SJF":
		return SJFCompare
	default:
		return nil
	}
}

func ObtenerIDCPU(procesoBuscado *structs.PCB) (string, bool) {
	slog.Debug("quiero procEjec mutex")
	variables.ProcEjecMutex.Lock()
	slog.Debug("tomo procEjec mutex")
	defer slog.Debug("libero procEjec mutex")
	defer variables.ProcEjecMutex.Unlock()
	for idCPU, proceso := range variables.ProcesosEnEjecucion {
		if proceso == procesoBuscado {
			return idCPU, true
		}
	}
	return "", false
}
