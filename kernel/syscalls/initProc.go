package syscalls

import (
	"fmt"
	"log/slog"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func InitProc(path string, size uint) {

	variables.PIDLibreMutex.Lock()
	newPCB := &structs.PCB{
		PID:                   variables.PIDLibre,
		PC:                    0,
		ME:                    structs.MetricasEstado{},
		MT:                    structs.MetricasTemporales{},
		RafagaEjecutadaActual: 0,
		EstimacionRafaga:      float64(variables.KernelConfig.InitialEstimate),
	}
	variables.PIDLibreMutex.Unlock()
	proceso := structs.Proceso{
		PCB:  newPCB,
		Path: path,
		Size: size,
	}

	variables.PIDLibreMutex.Lock()
	variables.PIDLibre++
	variables.PIDLibreMutex.Unlock()
	variables.ProcAsociadosMutex.Lock()
	slog.Debug(fmt.Sprintf("## (%d) - Inicializa el proceso", proceso.PCB.PID))
	variables.ProcesoAsociados[proceso.PCB.PID] = proceso
	variables.ProcAsociadosMutex.Unlock()
	variables.PCBmutex.Lock()
	variables.PCBAsociados[proceso.PCB.PID] = proceso.PCB
	variables.PCBmutex.Unlock()
	funciones.AgregarAColaNew(proceso)
}
