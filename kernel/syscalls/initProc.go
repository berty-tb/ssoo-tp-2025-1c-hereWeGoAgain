package syscalls

import (
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func InitProc(path string, size uint) {
	newPCB := &structs.PCB{
		PID:              variables.PIDLibre,
		PC:               0,
		ME:               structs.MetricasEstado{},
		MT:               structs.MetricasTemporales{},
		EstimacionRafaga: float64(variables.KernelConfig.InitialEstimate),
		RafagaRestante:   float64(variables.KernelConfig.InitialEstimate),
	}
	proceso := structs.Proceso{
		PCB:  newPCB,
		Path: path,
		Size: size,
	}

	variables.PIDLibre++
	variables.ProcesoAsociados[proceso.PCB.PID] = proceso
	variables.PCBAsociados[proceso.PCB.PID] = proceso.PCB
	funciones.AgregarAColaNew(proceso)
}
