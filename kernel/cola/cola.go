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

// TODO
// pcb.MT.TimeSpentNew = ... ??? como manejamos esto?
func SetReady(pcb structs.PCB) {
	ColaReady.Items = append(ColaReady.Items, pcb)
	pcb.ME.TimesReady++
}

func SetExec(pcb structs.PCB) {
	ColaExec.Items = append(ColaExec.Items, pcb)
	pcb.ME.TimesExec++
}

func SetExit(pcb structs.PCB) {
	ColaExit.Items = append(ColaExit.Items, pcb)
	pcb.ME.TimesExit++
}

func SetBlocked(pcb structs.PCB) {
	ColaBlocked.Items = append(ColaBlocked.Items, pcb)
	pcb.ME.TimesBlocked++
}

func SetSuspBlocked(pcb structs.PCB) {
	ColaSuspBlocked.Items = append(ColaSuspBlocked.Items, pcb)
	pcb.ME.TimesSuspBlocked++
}

func SetSuspReady(pcb structs.PCB) {
	ColaSuspReady.Items = append(ColaSuspReady.Items, pcb)
	pcb.ME.TimesSuspReady++
}
