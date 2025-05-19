package syscalls

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func IO(io string, useTime uint, proceso *structs.PCB) {
	if !funciones.IOExiste(io) {
		log.Printf("El módulo de IO %s no existe. Enviando proceso %d a EXIT", io, proceso.PID)
		funciones.SetExit(proceso)
		return
	}

	if variables.IOExecuting[io] != nil {
		log.Printf("El módulo de IO %s está ocupado. Enviando proceso %d a BLOCKED", io, proceso.PID)
		// log.Printf("## (%d) - Bloqueado por IO: %s", proceso.PID, io) [log obligatorio?]
		variables.IOBlockedCola[io] = append(variables.IOBlockedCola[io], proceso)
		funciones.SetBlocked(proceso)
		return
	}

	funciones.EnviarSolicitudIO(variables.IOmodules[io], proceso.PID, int(useTime))

	variables.IOExecuting[io] = proceso

	// preguntar por manejo de cola de bloqueados de la io solicitada
	// y cómo manejar mensajes y avisos de IO para invocar esto
}
