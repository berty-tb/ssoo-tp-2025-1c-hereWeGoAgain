package syscalls

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cola"
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func INIT_PROC(archivoPseudocodigo string, tamanioProceso uint) {
	var newPCB structs.PCB
	newPCB.PID, _ = funciones.ObtenerPID(archivoPseudocodigo)
	cola.Queue(newPCB)
}
