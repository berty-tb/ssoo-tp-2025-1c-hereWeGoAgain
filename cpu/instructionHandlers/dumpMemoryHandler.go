package instructionHandlers

import (
	//"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func DumpMemoryHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	log.Printf("Ejecutando NOOP...")

	// TODO
	return nil

}

func realizarSyscallDumpMemory(r http.Request, w *http.ResponseWriter) {
	// TODO
}
