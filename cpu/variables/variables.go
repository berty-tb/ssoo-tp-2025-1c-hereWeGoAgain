package variables

import (
	"net/http"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

var CPUConfig globals.CPU

var CPUClient = http.Client{}

var SetDeInstrucciones = map[string]globals.Instruccion{
	"NOOP": {
		Codigo:     "NOOP",
		Argumentos: []string{},
	},
	"WRITE": {
		Codigo:     "WRITE",
		Argumentos: []string{"dirección", "dato"},
	},
	"IO": {
		Codigo:     "IO",
		Argumentos: []string{"tiempo"},
	},
}
