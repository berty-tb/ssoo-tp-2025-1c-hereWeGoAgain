package instructionHandlers

import (
	"fmt"
	"log"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func GotoHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	direccion_destino, err := strconv.ParseUint(Argumentos[0], 10, 32)
	if err != nil {
		return fmt.Errorf("error parsing Argumentos[0] to uint: %v", err)
	}

	modificarPC(interfazProceso.PID, uint(direccion_destino))

	log.Printf("Ejecutando GOTO a la dirección %d", direccion_destino)
	return nil
}
