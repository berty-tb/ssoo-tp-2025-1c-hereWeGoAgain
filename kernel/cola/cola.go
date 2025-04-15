package cola

import (
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

type Cola struct {
	Items []structs.PCB
}

var colaNew Cola
var colaReady Cola
var colaExec Cola
var colaExit Cola
var colaBlocked Cola
var colaSuspBlocked Cola
var colaSuspReady Cola

func Queue(colaProcesos *Cola, pcb structs.PCB) {
	colaProcesos.Items = append(colaProcesos.Items, pcb)
} //no devuelve nada, solo agrega el proceso a la cola
