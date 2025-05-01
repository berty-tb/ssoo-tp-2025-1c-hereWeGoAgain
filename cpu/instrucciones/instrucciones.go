package instrucciones

import (
	"fmt"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func NoopHandler(Cpu *globals.CPU, Argumentos []string) error {
	fmt.Printf("Ejecutando NOOP...")
	return nil
}

func WriteHandler(Cpu *globals.CPU, Argumentos []string) error {
	//TODO: implementar lógica real
	fmt.Printf("Ejecutando WRITE...")
	return nil
}

func ReadHandler(Cpu *globals.CPU, Argumentos []string) error {
	//TODO: implementar lógica real
	return nil
}
