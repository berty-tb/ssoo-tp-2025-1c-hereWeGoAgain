package instructionHandlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"log"
	"strconv"
)

func GotoHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	parsedValue, err := strconv.ParseUint(Argumentos[0], 10, 32)
	if err != nil {
		return fmt.Errorf("error parsing Argumentos[0] to uint: %v", err)
	}
	interfazProceso.PC = uint(parsedValue)
	log.Printf("Ejecutando GOTO a la dirección %d", interfazProceso.PC)
	return nil
}
