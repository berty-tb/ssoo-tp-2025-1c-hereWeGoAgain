package cola

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

// TODO
// REFACTOR para manejar struct proceso en vez de PCB? investigar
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

func Dequeue(colaProcesos Cola) (structs.PCB, bool) {
	if len(colaProcesos.Items) == 0 {
		log.Println("Cola vacía")
		return structs.PCB{}, false
	}
	item := colaProcesos.Items[len(colaProcesos.Items)-1]
	colaProcesos.Items = colaProcesos.Items[:len(colaProcesos.Items)-1] // Elimina el último elemento
	return item, true
	// Retorna el último elemento y true si pudo hacerse el dequeue
}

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
