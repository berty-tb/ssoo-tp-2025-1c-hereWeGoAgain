package cicloInstruccion

import (
	"fmt"
	"log/slog"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func Execute(instruccionDecodificada globals.Instruccion, interfazProceso *globals.InterfazProceso) error {
	cpu := &variables.CPUConfig

	slog.Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s", interfazProceso.PID, instruccionDecodificada.Codigo, instruccionDecodificada.Argumentos))

	err := instruccionDecodificada.Handler(cpu, interfazProceso, instruccionDecodificada.Argumentos)
	if err != nil {
		return fmt.Errorf("error al ejecutar la instrucción: %s", err.Error())
	}

	if instruccionDecodificada.Codigo == "" {
		return fmt.Errorf("instrucción vacía")
	}

	return nil
}
