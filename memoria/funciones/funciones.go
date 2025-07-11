package funciones

import (
	"bufio"
	"errors"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memoria/variables"
	"log"
	"os"
	"time"
)

func LeerPseudocodigo(pid uint, path string, memoria map[uint][]string) error {
	file, err := os.Open(path)
	if err != nil {
		fmt.Printf("[ERROR] PID: %d - Error al abrir el archivo %s: %s\n", pid, path, err.Error())
		return err
	}
	defer file.Close()

	instrucciones, err := leerInstruccionesDelArchivo(file)
	if err != nil {
		return err
	}

	fmt.Printf("[DEBUG] PID: %d - Instrucciones cargadas (%d): %v\n", pid, len(instrucciones), instrucciones)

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
		log.Printf("[ERROR] Error al leer el archivo: %s\n", err.Error())
		return nil, err
	}

	return instrucciones, nil
}

func HayMemoriaParaProceso(tamanioProceso uint) bool {
	frameSize := uint(variables.MemoryConfig.PageSize)

	log.Printf("TAMAÑO DE PROCESO : %d, FRAME SIZE: %d\n", tamanioProceso, frameSize)

	variables.FramesOcupadosMutex.RLock()
	defer variables.FramesOcupadosMutex.RUnlock()

	framesOcupados := variables.BitMap
	framesNecesarios := (tamanioProceso + frameSize - 1) / frameSize

	log.Printf("NECESITO  ESTOS FRAMES: %d\n", framesNecesarios)

	libres := uint(0)
	for _, ocupado := range framesOcupados {
		if !ocupado {
			libres++
		}
	}
	log.Printf("FRAMES LIBRES: %d\n", libres)
	return libres >= framesNecesarios
}

func AccesoTablaPaginas(pid uint, direccionLogica uint) (int, error) {
	variables.ProcesosMutex.RLock()
	proceso, ok := variables.Procesos[pid]
	variables.ProcesosMutex.RUnlock()
	if !ok {
		return -1, errors.New("proceso no encontrado")
	}

	indices, _ := TraducirDireccionLogica(direccionLogica)
	tablaActual := proceso.TablaRaiz

	for nivel, indice := range indices {
		variables.ProcesosMutex.Lock()
		proceso.Metricas.AccessToPageTables++
		variables.ProcesosMutex.Unlock()
		time.Sleep(time.Duration(variables.MemoryConfig.MemoryDelay))

		if indice >= len(tablaActual.Entradas) {
			return -1, errors.New("índice fuera de rango")
		}
		entrada := tablaActual.Entradas[indice]
		if entrada == nil || !entrada.Presente {
			return -1, errors.New("página no presente")
		}

		if nivel < variables.MemoryConfig.NumberOfLevels-1 {
			tablaActual = entrada.SiguienteNivel
			if tablaActual == nil {
				return -1, errors.New("nivel intermedio vacío")
			}
		} else {
			return entrada.NumeroMarco, nil
		}
	}
	return -1, errors.New("acceso a tabla fallido")
}
