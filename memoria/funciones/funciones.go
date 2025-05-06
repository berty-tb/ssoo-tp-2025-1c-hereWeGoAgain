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

	memoria[pid] = instrucciones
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

// CORREGIR ESTA FUNCIÓN
/*
func inicializarMarcos() {
	numMarcos := variables.MemoryConfig.MemorySize / variables.MemoryConfig.PageSize
	variables.Marcos = make([]globals.Frame, numMarcos)

	for i := 0; i < numMarcos; i++ {
		variables.Marcos[i] = globals.Frame{
			ID:      i,
			Ocupado: false, // Inicialmente todos los marcos están libres

		}

		instrucciones, error := memoria[uint(pid)]
		if !error {
			jsonR.RespondWithError(w, http.StatusNotFound, fmt.Sprintf("No se encontró el PID %d", pid))
			return
		}

		if pc < 0 || pc >= len(instrucciones) {
			jsonR.RespondWithError(w, http.StatusBadRequest, fmt.Sprintf("error: PC %d fuera de rango", pc))
			return
		}

		instruccion := instrucciones[pc]

		answer := globals.RespuestaInstruccion{
			InterfazProceso: globals.InterfazProceso{PID: uint(pid), PC: uint(pc)},
			Instruccion:     instruccion,
		}

		instAnswers, err := json.Marshal(answer) // Lo que se le manda a la CPU

		if err != nil {
			jsonR.RespondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Error al codificar el mensaje: %s", err.Error()))
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write(instAnswers)
		// TODO: responder así
		// jsonR.RespondWithJSON(w, 200, answer)
	}
}
*/
