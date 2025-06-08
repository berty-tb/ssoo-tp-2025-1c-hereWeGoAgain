package instructionHandlers

import (
	"fmt"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func GotoHandler(Cpu *globals.CPU, interfazProceso *globals.InterfazProceso, Argumentos []string) error {
	programCounter, err := strconv.ParseUint(Argumentos[0], 10, 32)
	if err != nil {
		return fmt.Errorf("error parsing Argumentos[0] to uint: %v", err)
	}

	fmt.Println("PID PRE GOTO: ", interfazProceso.PID)
	fmt.Println("PC PRE GOTO: ", interfazProceso.PC)

	*interfazProceso = globals.InterfazProceso{PC: uint(programCounter), PID: interfazProceso.PID}

	fmt.Println("PID POST GOTO: ", interfazProceso.PID)
	fmt.Println("PC POST GOTO: ", interfazProceso.PC)

	return nil
}
