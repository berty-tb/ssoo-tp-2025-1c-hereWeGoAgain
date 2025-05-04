package instructionHandlers

import (
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

var SetDeInstrucciones = map[string]globals.Instruccion{
	"NOOP": {
		Codigo:             "NOOP",
		Argumentos:         []string{},
		Handler:            NoopHandler,
		RequiereTraduccion: false,
	},
	"WRITE": {
		Codigo:             "WRITE",
		Argumentos:         []string{"dirección", "dato"},
		Handler:            WriteHandler,
		RequiereTraduccion: true,
	},
	"READ": {
		Codigo:             "READ",
		Argumentos:         []string{"dirección", "tamanio"},
		Handler:            ReadHandler,
		RequiereTraduccion: true,
	},
	"GOTO": {
		Codigo:             "GOTO",
		Argumentos:         []string{"valor"},
		Handler:            GotoHandler,
		RequiereTraduccion: false,
	},
	"IO": {
		Codigo:             "IO",
		Argumentos:         []string{"dispositivo", "tiempo"},
		Handler:            IOHandler,
		RequiereTraduccion: false,
	},
}
