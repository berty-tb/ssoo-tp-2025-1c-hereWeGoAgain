package instructionHandlers

import (
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func NoopHandler(Cpu *globals.CPU, interfazProceso *globals.InterfazProceso, Argumentos []string) error {
	(*interfazProceso).PC += 1
	return nil
}
