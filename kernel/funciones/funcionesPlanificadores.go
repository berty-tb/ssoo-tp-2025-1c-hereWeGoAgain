package funciones

import "github.com/sisoputnfrba/tp-golang/utils/structs"

// ////////////////////////////////////// FIFO ////////////////////////////////////////
func Planificar(proceso structs.Proceso) {
	// Se agrega el PCB a la cola de NEW en la última posición
	// Este planificador no hace nada mas que eso, siempre corresponde el ingreso a la cola de NEW
	Queue(proceso)
}

// función más completa para FIFO, incluye:
// procesos NEW -> READY
// solicitud de memoria
// logs obligatorios
/*
func Planificar(pcb structs.PCB) {
	cola.Queue(newPCB)
	log.Printf("## (%d) Se crea el proceso - Estado: NEW", newPCB.PID)

	// Intentar mover procesos de NEW a READY
	for len(cola.ColaNew.Items) > 0 {
		proceso := cola.ColaNew.Items[0]            // FIFO: toma el primer proceso en NEW
		err := SolicitarMemoria(pathProceso, tamanioProceso, proceso.PID)
		if !err {
			cola.Dequeue(cola.ColaNew) // Sacar el proceso de NEW
			cola.SetReady(proceso)     // Mover el proceso a READY
			log.Printf("## (%d) Pasa del estado NEW al estado READY", proceso.PID)
		} else {
			log.Printf("## (%d) No hay espacio en memoria. Proceso permanece en NEW", proceso.PID)
			break // Si no hay espacio, detener el intento de mover procesos
		}
	}
} */

// ////////////////////////////////////// PMCP ////////////////////////////////////////
func InsertarOrdenadoPorTamanio(proceso structs.Proceso) {
	index := 0
	for index < len(ColaNew.Items) && ColaNew.Items[index].Size < proceso.Size {
		index++
	}
	ColaNew.Items = append(ColaNew.Items[:index], append([]structs.Proceso{proceso}, ColaNew.Items[index:]...)...)
}
