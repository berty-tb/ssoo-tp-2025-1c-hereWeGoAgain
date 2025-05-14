package funciones

import "github.com/sisoputnfrba/tp-golang/utils/structs"

// ////////////////////////////////////// FIFO ////////////////////////////////////////

// ////////////////////////////////////// PMCP ////////////////////////////////////////
func InsertarOrdenadoPorTamanio(proceso structs.Proceso) {
	index := 0
	for index < len(ColaNew.Items) && ColaNew.Items[index].Size < proceso.Size {
		index++
	}
	ColaNew.Items = append(ColaNew.Items[:index], append([]structs.Proceso{proceso}, ColaNew.Items[index:]...)...)
}
