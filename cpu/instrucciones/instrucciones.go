package instrucciones

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func NoopHandler(Cpu *globals.CPU, Argumentos []string) error {
	log.Printf("Ejecutando NOOP...")
	return nil
}

func WriteHandler(Cpu *globals.CPU, Argumentos []string) error {
	//TODO: implementar lógica real
	log.Printf("Ejecutando WRITE...")
	return nil
}

func ReadHandler(Cpu *globals.CPU, Argumentos []string) error {
	//TODO: implementar lógica real
	return nil
}

func GotoHandler(Cpu *globals.CPU, Argumentos []string) error {
	//TODO: implementar lógica real
	return nil
}

func IOHandler(Cpu *globals.CPU, Argumentos []string) error {
	//TODO: implementar lógica real
	return nil
}
