package cicloInstruccion

import (
	"fmt"
	"log"
	"strings"

	"github.com/sisoputnfrba/tp-golang/cpu/instructionHandlers"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func Decode(respuestaInstruccion globals.RespuestaInstruccion) (globals.Instruccion, error) {
	interfazInstruccion := strings.Fields(respuestaInstruccion.Instruccion)

	codigo := interfazInstruccion[0]
	argumentos := interfazInstruccion[1:]

	instr, existe := instructionHandlers.SetDeInstrucciones[codigo]
	if !existe {
		return globals.Instruccion{}, fmt.Errorf("instrucción '%s' no reconocida", codigo)
	}

	if len(argumentos) < len(instr.Argumentos) {
		return globals.Instruccion{}, fmt.Errorf("cantidad de parámetros incorrecta")
	}

	instruccion := globals.Instruccion{
		Codigo:     codigo,
		Argumentos: argumentos,
		Handler:    instr.Handler,
	}

	log.Printf("## PID: <%d> - DECODE - Instrucción: %s - Parámetros: %v", respuestaInstruccion.InterfazProceso.PID, codigo, argumentos)

	return instruccion, nil
}
