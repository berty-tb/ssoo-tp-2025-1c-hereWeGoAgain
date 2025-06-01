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
	pageSize := variables.MemoryConfig.PageSize

	variables.SwapMutex.RLock()
	entrada, ok := variables.SwapTable[pid][nroPagina]
	variables.SwapMutex.RUnlock()

	if !ok {
		return nil, fmt.Errorf("la página %d del proceso %d no se encuentra en swap", nroPagina, pid)
	}

	buf := make([]byte, pageSize)
	variables.SwapMutex.RLock()
	_, err := variables.SwapFile.ReadAt(buf, int64(entrada.Offset))
	variables.SwapMutex.RUnlock()

	if err != nil {
		return nil, fmt.Errorf("error al leer página swap: %v", err)
	}
	return buf, nil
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

	return nil
}
