package funciones

import (
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
	"log"
)

// TODO
// REFACTOR para manejar struct proceso en vez de PCB? investigar
type Cola struct {
	Items []*structs.PCB
}

type ColaConInfo struct {
	Items []structs.Proceso
}

var ColaNew ColaConInfo
var ColaReady Cola
var ColaExec Cola
var ColaExit Cola
var ColaBlocked Cola
var ColaSuspBlocked Cola
var ColaSuspReady Cola

func Queue(proceso structs.Proceso) {
	ColaNew.Items = append(ColaNew.Items, proceso)
	proceso.PCB.ME.TimesNew++
} //no devuelve nada, solo agrega el proceso a la cola de new

func setNew(proceso structs.Proceso) {
	proceso.PCB.ME.TimesNew++
	variables.PCBAsociados[proceso.PCB.PID] = proceso.PCB
	log.Printf("## (%d) Se crea el proceso - Estado: NEW", proceso.PCB.PID)
}

func DequeueNew() (structs.Proceso, bool) {
	if len(ColaNew.Items) == 0 {
		log.Println("Cola vacía")
		return structs.Proceso{}, false
	}
	item := ColaNew.Items[len(ColaNew.Items)-1]
	ColaNew.Items = ColaNew.Items[:len(ColaNew.Items)-1] // Elimina el último elemento
	return item, true
	// Retorna el último elemento y true si pudo hacerse el dequeue
}

func Dequeue(unaCola Cola) (structs.PCB, bool) {
	if len(unaCola.Items) == 0 {
		log.Println("cola vacía")
		return structs.PCB{}, false
	}
	item := unaCola.Items[len(unaCola.Items)-1]
	unaCola.Items = unaCola.Items[:len(unaCola.Items)-1] // Elimina el último elemento
	return *item, true
	// Retorna el último elemento y true si pudo hacerse el dequeue
}

// TODO
// pcb.MT.TimeSpentNew = ... ??? como manejamos esto?
func SetReady(pcb *structs.PCB) {
	ColaReady.Items = append(ColaReady.Items, pcb)
	pcb.ME.TimesReady++
}

func SetExec(pcb *structs.PCB) {
	ColaExec.Items = append(ColaExec.Items, pcb)
	pcb.ME.TimesExec++
}

func SetExit(pcb *structs.PCB) {
	ColaExit.Items = append(ColaExit.Items, pcb)
	pcb.ME.TimesExit++
}

func SetBlocked(pcb *structs.PCB) {
	ColaBlocked.Items = append(ColaBlocked.Items, pcb)
	pcb.ME.TimesBlocked++
}

func SetSuspBlocked(pcb *structs.PCB) {
	ColaSuspBlocked.Items = append(ColaSuspBlocked.Items, pcb)
	pcb.ME.TimesSuspBlocked++
}

func SetSuspReady(pcb *structs.PCB) {
	ColaSuspReady.Items = append(ColaSuspReady.Items, pcb)
	pcb.ME.TimesSuspReady++
}
