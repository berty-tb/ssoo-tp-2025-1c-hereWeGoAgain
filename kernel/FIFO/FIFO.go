package FIFO

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cola"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func Planificar(pcb structs.PCB) {
	// Se agrega el PCB a la cola de NEW en la última posición
	// Este planificador no hace nada mas que eso, siempre corresponde el ingreso a la cola de NEW
	cola.Queue(pcb)
}
