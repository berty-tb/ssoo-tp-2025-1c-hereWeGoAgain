package instrucciones

import (
	"fmt"
	"log"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func NoopHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	log.Printf("Ejecutando NOOP...")
	interfazProceso.PC++
	return nil
}

func WriteHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	direccionLogica := Argumentos[0]
	datos := Argumentos[1]

	direccionFisica, err := traducirDireccion(direccionLogica)
	if err != nil {
		return fmt.Errorf("error traduciendo dirección lógica: %v", err)
	}

	err = escribirMemoria(direccionFisica, datos)
	if err != nil {
		return fmt.Errorf("error escribiendo en memoria: %v", err)
	}

	// Acá deberíamos hacer una query a Memoria para que haga efectiva la operación de escritura

	// log obligatorio
	log.Printf("PID: <%d> - Acción: ESCRIBIR - Dirección Física: <%s> - Valor: <%s>", interfazProceso.PID, direccionFisica, datos)
	interfazProceso.PC++
	return nil
}

func ReadHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	direccionLogica := Argumentos[0]
	tamanio := Argumentos[1]

	direccionFisica, err := traducirDireccion(direccionLogica)
	if err != nil {
		return fmt.Errorf("error traduciendo dirección lógica: %v", err)
	}

	valorLeido, err := leerMemoria(direccionFisica, tamanio)
	if err != nil {
		return fmt.Errorf("error escribiendo en memoria: %v", err)
	}

	// Acá deberíamos hacer una query a Memoria para que haga efectiva la operación de lectura

	// log obligatorio
	log.Printf("PID: <%d> - Acción: LEER - Dirección Física: <%s> - Valor: <%s>", interfazProceso.PID, direccionFisica, valorLeido)
	interfazProceso.PC++
	return nil
}

func GotoHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	parsedValue, err := strconv.ParseUint(Argumentos[0], 10, 32)
	if err != nil {
		return fmt.Errorf("error parsing Argumentos[0] to uint: %v", err)
	}
	interfazProceso.PC = uint(parsedValue)
	log.Printf("Ejecutando GOTO a la dirección %d", interfazProceso.PC)
	return nil
}

func IOHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	//TODO: implementar lógica real
	return nil
}

func traducirDireccion(direccionLogica string) (string, error) {
	// TODO: Implementar lógica real para traducir la dirección
	return "<direccion_fisica>", nil
}

func escribirMemoria(direccion string, datos string) error {
	// TODO: Implementar lógica real para escribir en memoria
	return nil
}

func leerMemoria(direccion string, tamanio string) (string, error) {
	// TODO: Implementar lógica real para escribir en memoria
	return "<datos_leidos>", nil
}
