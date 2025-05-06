package instructionHandlers

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func NoopHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	log.Printf("Ejecutando NOOP...")

	valor := interfazProceso.PC + 1
	modificarPC(interfazProceso.PID, valor)

	return nil
}
