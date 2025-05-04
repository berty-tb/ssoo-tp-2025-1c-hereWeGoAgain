package instructionHandlers

import (
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"log"
)

func NoopHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	log.Printf("Ejecutando NOOP...")
	interfazProceso.PC++
	return nil
}
