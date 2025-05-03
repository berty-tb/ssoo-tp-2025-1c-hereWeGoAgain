package variables

import (
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/instrucciones"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

var CPUConfig globals.CPU

var CPUClient = http.Client{}

var SetDeInstrucciones = map[string]globals.Instruccion{
	"NOOP": {
		Codigo:             "NOOP",
		Argumentos:         []string{},
		Handler:            instrucciones.NoopHandler,
		RequiereTraduccion: false,
	},
	"WRITE": {
		Codigo:             "WRITE",
		Argumentos:         []string{"dirección", "dato"},
		Handler:            instrucciones.WriteHandler,
		RequiereTraduccion: true,
	},
	"READ": {
		Codigo:             "READ",
		Argumentos:         []string{"dirección", "tamanio"},
		Handler:            instrucciones.ReadHandler,
		RequiereTraduccion: true,
	},
	"GOTO": {
		Codigo:             "GOTO",
		Argumentos:         []string{"valor"},
		Handler:            instrucciones.GotoHandler,
		RequiereTraduccion: false,
	},
	"IO": {
		Codigo:             "IO",
		Argumentos:         []string{"dispositivo", "tiempo"},
		Handler:            instrucciones.IOHandler,
		RequiereTraduccion: false,
	},
}
