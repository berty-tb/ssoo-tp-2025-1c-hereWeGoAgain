package FIFO

import "log"

// voy a implementar una cola primero como un slice
// esto es como una primer idea
// quizás lo ideal sería usar una lista o alguna otra estructura
// de datos más compleja que permita mayor funcionalidad
// especialmente cuando lleguemos a SJF y SRT

//import ("github.com/sisoputnfrba/tp-golang/utils/models") importar luego de mergear

type Cola struct {
	items []models.PCB // Esto se arregla al mergear
}

func push(colaProcesos *Cola, pcb models.PCB) {
	colaProcesos.items = append(colaProcesos.items, pcb)
}

func pop(colaProcesos *Cola) (models.PCB, bool) { //también existe la posibilidad de devolver true si se pudo hacer el pop y false si no pudo hacerse
	if len(colaProcesos.items) == 0 {
		log.Println("Cola vacía")
		return models.PCB{}, false
		// Retorna un PCB vacío y false si la cola está vacía
	}
	item := colaProcesos.items[0]
	colaProcesos.items = colaProcesos.items[1:] // Elimina el primer elemento
	return item, true
	// Retorna el primer elemento y true si pudo hacerse el pop
}

func PlanificadorFIFO() {} // TODO
