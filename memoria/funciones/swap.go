package funciones

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"os"
)

func InitSwap() error {
	file, err := os.OpenFile(variables.MemoryConfig.SwapfilePath, os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("error abriendo archivo swap: %v", err)
	}

	if variables.MemoryConfig.SwapfilePath == "" {
		return fmt.Errorf("el path del archivo de swap no está definido en la configuración")
	}

	variables.SwapFile = file
	variables.SwapTable = make(map[uint]map[uint]globals.EntradaSwap)
	variables.PaginaLibre = 0

	return nil
}

func EscribirPaginaASwap(pid uint, nroPagina uint, contenido []byte) error {
	pageSize := variables.MemoryConfig.PageSize

	if len(contenido) != pageSize {
		return fmt.Errorf("el tamaño de la página (%d) no coincide con PageSize (%d)", len(contenido), pageSize)
	}

	variables.SwapMutex.Lock()
	defer variables.SwapMutex.Unlock()

	offset := variables.PaginaLibre
	_, err := variables.SwapFile.WriteAt(contenido, int64(offset))
	if err != nil {
		return fmt.Errorf("error al escribir en el archivo swap: %v", err)
	}

	if _, ok := variables.SwapTable[pid]; !ok {
		variables.SwapTable[pid] = make(map[uint]globals.EntradaSwap)
	}
	variables.SwapTable[pid][nroPagina] = globals.EntradaSwap{
		Offset: offset,
	}
	variables.PaginaLibre += pageSize

	return nil
}
func LeerPaginaDeSwap(pid uint, nroPagina uint) ([]byte, error) {
	entrada, ok := variables.SwapTable[pid][nroPagina]
	if !ok {
		return nil, fmt.Errorf("la página %d del proceso %d no está en SWAP", nroPagina, pid)
	}

	pageSize := variables.MemoryConfig.PageSize
	contenido := make([]byte, pageSize)

	_, err := variables.SwapFile.ReadAt(contenido, int64(entrada.Offset))
	if err != nil {
		return nil, fmt.Errorf("error al leer la página desde el archivo swap: %v", err)
	}

	return contenido, nil
}

func EliminarPaginaDeSwap(pid uint, nroPagina uint) error {
	_, ok := variables.SwapTable[pid][nroPagina]
	if !ok {
		return fmt.Errorf("la página %d del proceso %d no está en SWAP", nroPagina, pid)
	}

	delete(variables.SwapTable[pid], nroPagina)

	// Si ya no quedan más páginas para ese proceso, eliminamos el proceso de la SwapTable
	if len(variables.SwapTable[pid]) == 0 {
		delete(variables.SwapTable, pid)
	}

	// Aquí podríamos marcar la página como libre en el archivo SWAP
	// Si tienes un sistema de bitmap para gestionar el espacio libre, lo actualizas aquí.
	// Por ahora, dejamos un comentario ya que no tienes ese sistema implementado.

	// Si estás usando un bitmap o cualquier otro sistema de gestión de espacio,
	// podrías hacer algo como:
	// variables.SwapFile.Bitmap[entrada.Offset] = false

	// Si no estás utilizando un sistema de bitmap, este paso no es necesario.

	return nil
}
