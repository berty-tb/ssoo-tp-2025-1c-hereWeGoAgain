package cicloInstruccion

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/instructionHandlers"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"log"
	"strings"
)

func Decode(respuestaInstruccion globals.RespuestaInstruccion) (globals.Instruccion, globals.InterfazProceso, error) {
	interfazInstruccion := strings.Fields(respuestaInstruccion.Instruccion)

	codigo := interfazInstruccion[0]
	argumentos := interfazInstruccion[1:]

	instr, existe := instructionHandlers.SetDeInstrucciones[codigo]
	if !existe {
		return globals.Instruccion{}, respuestaInstruccion.InterfazProceso, fmt.Errorf("instrucción '%s' no reconocida", codigo)
	}

	if len(argumentos) < len(instr.Argumentos) {
		return globals.Instruccion{}, respuestaInstruccion.InterfazProceso, fmt.Errorf("cantidad de parámetros incorrecta")
	}

	instruccion := globals.Instruccion{
		Codigo:     codigo,
		Argumentos: argumentos,
		Handler:    instr.Handler,
	}

	log.Printf("## PID: <%d> - DECODE - Instrucción: %s - Parámetros: %v", respuestaInstruccion.InterfazProceso.PID, codigo, argumentos)

	return instruccion, respuestaInstruccion.InterfazProceso, nil
}
