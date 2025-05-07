package syscalls

import (
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func DumpMemory(pcb structs.PCB) {
	funciones.SetExit(&pcb)
	funciones.SetReady(&pcb)
}
