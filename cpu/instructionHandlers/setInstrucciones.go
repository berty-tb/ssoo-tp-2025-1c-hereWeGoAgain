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
	"INIT_PROC": {
		Codigo:             "INIT_PROC",
		Argumentos:         []string{"archivoPseudocodigo", "tamanioProceso"},
		Handler:            INIT_PROC_Handler,
		RequiereTraduccion: false,
	},
	"DUMP_MEMORY": {
		Codigo:             "DUMP_MEMORY",
		Argumentos:         []string{},
		Handler:            DumpMemoryHandler,
		RequiereTraduccion: false,
	},
	"EXIT": {
		Codigo:             "EXIT",
		Argumentos:         []string{},
		Handler:            exitHandler,
		RequiereTraduccion: false,
	},
}
