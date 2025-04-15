package FIFO

/*
import (

)
*/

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

*/
