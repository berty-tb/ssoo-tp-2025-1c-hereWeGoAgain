package cola

import (
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

type Cola struct {
	Items []structs.PCB
}

var ColaNew Cola
var ColaReady Cola
var ColaExec Cola
var ColaExit Cola
var ColaBlocked Cola
var ColaSuspBlocked Cola
var ColaSuspReady Cola

func Queue(pcb structs.PCB) {
	ColaNew.Items = append(ColaNew.Items, pcb)
	pcb.ME.TimesNew++
} //no devuelve nada, solo agrega el proceso a la cola de new
