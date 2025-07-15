package syscalls

import (
	"fmt"
	"log/slog"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func InitProc(path string, size uint) {

	slog.Debug("quiero el pidlibre mutex")
	variables.PIDLibreMutex.Lock()
	slog.Debug("tomo el pidlibre mutex")
	newPCB := &structs.PCB{
		PID:                   variables.PIDLibre,
		PC:                    0,
		ME:                    structs.MetricasEstado{},
		MT:                    structs.MetricasTemporales{},
		RafagaEjecutadaActual: 0,
		EstimacionRafaga:      float64(variables.KernelConfig.InitialEstimate),
	}
	variables.PIDLibreMutex.Unlock()
	slog.Debug("libero el pidlibre mutex")
	proceso := structs.Proceso{
		PCB:  newPCB,
		Path: path,
		Size: size,
	}

	slog.Debug("quiero el pidlibre mutex")
	variables.PIDLibreMutex.Lock()
	slog.Debug("tomo el pidlibre mutex")
	variables.PIDLibre++
	variables.PIDLibreMutex.Unlock()
	slog.Debug("libero el pidlibre mutex")
	slog.Debug("quiero el procAsociados mutex")
	variables.ProcAsociadosMutex.Lock()
	slog.Debug("tomo el procAsociados mutex")
	slog.Debug(fmt.Sprintf("## (%d) - Inicializa el proceso", proceso.PCB.PID))
	variables.ProcesoAsociados[proceso.PCB.PID] = proceso
	variables.ProcAsociadosMutex.Unlock()
	slog.Debug("libero el procAsociados mutex")
	slog.Debug("quiero pcb mutex")
	variables.PCBmutex.Lock()
	slog.Debug("tomo pcb mutex")
	variables.PCBAsociados[proceso.PCB.PID] = proceso.PCB
	variables.PCBmutex.Unlock()
	slog.Debug("libero pcb mutex")
	funciones.AgregarAColaNew(proceso)
}
