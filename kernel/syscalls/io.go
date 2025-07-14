package syscalls

import (
	"fmt"
	"log/slog"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func IO(ioName string, useTime uint, proceso *structs.PCB) {
	var instanciaLibre *globals.InstanciaIO
	var recurso *globals.RecursoIO
	var existe bool

	slog.Debug("quiero iomutex por syscall io")
	variables.IoMutex.Lock()
	slog.Debug("tomo iomutex por syscall io")
	recurso, existe = variables.IOs[ioName]
	if !existe {
		variables.IoMutex.Unlock()
		slog.Debug("libero iomutex por syscall io")
		slog.Error(fmt.Sprintf("El módulo de IO %s no existe. Enviando proceso %d a EXIT", ioName, proceso.PID))
		funciones.FinalizarProceso(proceso.PID)
		return
	}

	entrada := &globals.EntradaColaIO{
		Proceso:  proceso,
		TiempoIO: int(useTime),
	}

	for _, inst := range recurso.Instancias {
		if inst.Libre && inst.Conectada {
			instanciaLibre = inst
			break
		}
	}

	if instanciaLibre != nil {
		instanciaLibre.ProcesoEnIO = proceso
		instanciaLibre.Libre = false
		variables.IoMutex.Unlock()
		slog.Debug("libero iomutex por syscall io")

		err := funciones.EnviarSolicitudIO(
			globals.BasicInterfazIO{
				Name:   recurso.Nombre,
				IP:     instanciaLibre.IP,
				Puerto: instanciaLibre.Puerto,
			},
			proceso.PID,
			int(useTime),
		)
		if err != nil {
			slog.Error(fmt.Sprintf("Error enviando solicitud de IO: %v", err))
			funciones.FinalizarProceso(proceso.PID)
			return
		}
		funciones.SetBlocked(proceso)
		go funciones.IniciarTimerSuspension(proceso)

		slog.Debug(fmt.Sprintf("Proceso %d ejecutando en IO '%s' directamente (%d ms)", proceso.PID, ioName, useTime))
	} else {
		recurso.Cola = append(recurso.Cola, entrada)
		variables.IoMutex.Unlock()
		slog.Debug("libero iomutex por syscall io")

		funciones.SetBlocked(proceso)
		go funciones.IniciarTimerSuspension(proceso)

		slog.Debug(fmt.Sprintf("=================================================="))
		slog.Debug(fmt.Sprintf("Proceso %d encolado en IO '%s' (tiempo: %d ms)", proceso.PID, ioName, useTime))
		slog.Debug(fmt.Sprintf("=================================================="))
	}
}
