package cicloInstruccion

import (
	"fmt"
	"log"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func Execute(instruccionDecodificada globals.Instruccion, interfazProceso *globals.InterfazProceso) error {
	cpu := &variables.CPUConfig

	log.Printf("## PID: %d - Ejecutando: %s - %s", interfazProceso.PID, instruccionDecodificada.Codigo, instruccionDecodificada.Argumentos)

	err := instruccionDecodificada.Handler(cpu, interfazProceso, instruccionDecodificada.Argumentos)
	if err != nil {
		return fmt.Errorf("error al ejecutar la instrucción: %s", err.Error())
	}

	if instruccionDecodificada.Codigo == "" {
		log.Printf("Error: Instrucción vacía")
		return fmt.Errorf("instrucción vacía")
	}

	return nil
}
