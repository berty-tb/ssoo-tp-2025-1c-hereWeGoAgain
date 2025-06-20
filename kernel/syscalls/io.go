package syscalls

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func IO(ioName string, useTime uint, proceso *structs.PCB) {
	variables.IoMutex.Lock()
	io, existe := variables.IOs[ioName]
	variables.IoMutex.Unlock()

	if !existe {
		log.Printf("El módulo de IO %s no existe. Enviando proceso %d a EXIT", ioName, proceso.PID)
		funciones.SetExit(proceso)
		return
	}

	entrada := &globals.EntradaColaIO{
		Proceso:  proceso,
		TiempoIO: int(useTime),
	}

	if io.Libre && io.ProcesoEnIO == nil {
		err := funciones.EnviarSolicitudIO(*io, proceso.PID, int(useTime))
		if err != nil {
			log.Printf("Error enviando solicitud de IO: %v", err)
			funciones.SetExit(proceso)
			return
		}
		io.ProcesoEnIO = proceso
		io.Libre = false
		funciones.SetBlocked(proceso)
		log.Printf("Proceso %d ejecutando en IO '%s' directamente (%d ms)", proceso.PID, ioName, useTime)
	} else {
		io.Cola = append(io.Cola, entrada)
		funciones.SetBlocked(proceso)
		funciones.IniciarTimerSuspension(proceso) // (no sé si está bien esto)
		log.Printf("Proceso %d encolado en IO '%s' (tiempo: %d ms)", proceso.PID, ioName, useTime)
	}
}
