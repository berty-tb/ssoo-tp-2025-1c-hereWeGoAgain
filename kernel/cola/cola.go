package cola

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

type Cola struct {
	items []structs.PCB // Esto se arregla al mergear
}

func Queue(colaProcesos *Cola, pcb structs.PCB) {
	colaProcesos.items = append(colaProcesos.items, pcb)
} //no devuelve nada, solo agrega el proceso a la cola

func Dequeue(colaProcesos *Cola) (structs.PCB, bool) {
	if len(colaProcesos.items) == 0 {
		log.Println("Cola vacía")
		return structs.PCB{}, false
	}
	item := colaProcesos.items[len(colaProcesos.items)-1]
	colaProcesos.items = colaProcesos.items[:len(colaProcesos.items)-1] // Elimina el último elemento
	return item, true
	// Retorna el último elemento y true si pudo hacerse el dequeue
}
