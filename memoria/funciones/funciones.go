package funciones

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

// LeerPseudocodigo Funcion para leer el pseudocodigo de un archivo y cargar instrucciones en un map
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

	memoria[pid] = instrucciones // ✅ Cargamos el slice en el map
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
