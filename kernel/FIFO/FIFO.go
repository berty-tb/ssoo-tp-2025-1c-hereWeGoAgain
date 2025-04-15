package FIFO

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/kernel/cola"
	"github.com/sisoputnfrba/tp-golang/kernel/funciones"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func Dequeue(colaProcesos *cola.Cola) (structs.PCB, bool) {
	if len(colaProcesos.Items) == 0 {
		log.Println("Cola vacía")
		return structs.PCB{}, false
	}
	item := colaProcesos.Items[len(colaProcesos.Items)-1]
	colaProcesos.Items = colaProcesos.Items[:len(colaProcesos.Items)-1] // Elimina el último elemento
	return item, true
	// Retorna el último elemento y true si pudo hacerse el dequeue
}

func PlanificadorFIFO(colaNEW *cola.Cola) {
	ok := true
	for ok {
		proceso, ok := Dequeue(colaNEW)
		if !ok {
			log.Println("No se pudo hacer dequeue")
			return
		}
		proceso.ME.TimesReady++
		// TODO
		// proceso.MT.TimeSpentNew ???? como le agrego el tiempo? como se el tiempo?
		funciones.SolicitarMemoria(proceso.PID)
		interfazProceso := globals.InterfazProceso{
			PID: proceso.PID,
			PC:  proceso.PC,
		}
		funciones.EnviarInterfazProceso(interfazProceso)
	}
}
