package FIFO

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

// voy a implementar una cola primero como un slice
// esto es como una primer idea
// quizás lo ideal sería usar una lista o alguna otra estructura
// de datos más compleja que permita mayor funcionalidad
// especialmente cuando lleguemos a SJF y SRT

//import ("github.com/sisoputnfrba/tp-golang/utils/structs") importar luego de mergear

type Cola struct {
	items []structs.PCB // Esto se arregla al mergear
}

func push(colaProcesos *Cola, pcb structs.PCB) {
	colaProcesos.items = append(colaProcesos.items, pcb)
}

func pop(colaProcesos *Cola) (structs.PCB, bool) { //también existe la posibilidad de devolver true si se pudo hacer el pop y false si no pudo hacerse
	if len(colaProcesos.items) == 0 {
		log.Println("Cola vacía")
		return structs.PCB{}, false
		// Retorna un PCB vacío y false si la cola está vacía
	}
	item := colaProcesos.items[0]
	colaProcesos.items = colaProcesos.items[1:] // Elimina el primer elemento
	return item, true
	// Retorna el primer elemento y true si pudo hacerse el pop
}

/*
func PlanificadorFIFO(colaNEW []structs.PCB) {
	for 1 == 1 { // Loop infinito para simular el planificador
		// Si la cola está vacía, salimos del loop
		pcb, quedanProcesos := pop(&colaNEW)
		if !quedanProcesos {
			log.Println("No hay procesos en la cola NEW")
			break
		}
		log.Printf("Mandando a ejecutar proceso %d\n", pcb.PID)
		EjecutarProcesoFIFO(pcb)
	}

} // TODO
*/

func EjecutarProcesoFIFO(pcb structs.PCB) {
	// TODO
	// Ejecutar el proceso
	// Debería ser un loop que ejecute el proceso hasta que termine (FIFO no tiene desalojo)
	// o hasta que se bloquee
	// Debería ir a la cola de bloqueados si se bloquea
	// Debería ir a la cola de terminados si termina

	// Supongo que esto se haría comunicandose con el CPU
	// para que el CPU ejecute el proceso según el PID que se le pase
}
