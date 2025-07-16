package funciones

import (
	"bufio"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"log/slog"
	"os"
)

func LeerPseudocodigo(pid uint, path string, memoria map[uint][]string) error {
	pullPath := fmt.Sprintf("%s/%s", variables.MemoryConfig.InstructionPath, path)
	file, err := os.Open(pullPath)
	if err != nil {
		slog.Error(fmt.Sprintf("[ERROR] PID: %d - Error al abrir el archivo %s: %s", pid, path, err.Error()))
		return err
	}
	defer file.Close()

	instrucciones, err := leerInstruccionesDelArchivo(file)
	if err != nil {
		return err
	}

	variables.MemoriaMutex.Lock()
	memoria[pid] = instrucciones
	variables.MemoriaMutex.Unlock()

	return nil
}

func leerInstruccionesDelArchivo(file *os.File) ([]string, error) {
	var instrucciones []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		instrucciones = append(instrucciones, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		slog.Error(fmt.Sprintf("[ERROR] Error al leer el archivo: %s", err.Error()))
		return nil, err
	}

	return instrucciones, nil
}

func HayMemoriaParaProceso(tamanioProceso uint) bool {
	frameSize := uint(variables.MemoryConfig.PageSize)

	variables.FramesOcupadosMutex.RLock()
	defer variables.FramesOcupadosMutex.RUnlock()

	framesOcupados := variables.BitMap
	framesNecesarios := (tamanioProceso + frameSize - 1) / frameSize

	libres := uint(0)
	for _, ocupado := range framesOcupados {
		if !ocupado {
			libres++
		}
	}

	return libres >= framesNecesarios
}
