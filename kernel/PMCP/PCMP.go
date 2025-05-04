package PMCP

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cola"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func InsertarOrdenadoPorTamanio(proceso structs.Proceso) {
	index := 0
	for index < len(cola.ColaNew.Items) && cola.ColaNew.Items[index].Size < proceso.Size {
		index++
	}
	cola.ColaNew.Items = append(cola.ColaNew.Items[:index], append([]structs.Proceso{proceso}, cola.ColaNew.Items[index:]...)...)
}
