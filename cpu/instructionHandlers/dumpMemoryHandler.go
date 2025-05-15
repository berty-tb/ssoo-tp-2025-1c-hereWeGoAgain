package instructionHandlers

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func DumpMemoryHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	log.Printf("Ejecutando DUMP_MEMORY...")

	err := realizarSyscallDumpMemory(interfazProceso)
	if err != nil {
		return fmt.Errorf("Error al realizar la syscall dump_memory")
	}

	nuevoPC := interfazProceso.PC + 1
	if err := modificarPC(interfazProceso.PID, nuevoPC); err != nil {
		return fmt.Errorf("fallo al modificar el PC del proceso: %w", err)
	}

	return nil
}

func realizarSyscallDumpMemory(interfazProceso globals.InterfazProceso) error {
	pid := interfazProceso.PID

	url := fmt.Sprintf("https://%v:%v/syscalls/DUMP_MEMORY?PID=%v",
		variables.CPUConfig.IpKernel,
		variables.CPUConfig.PortKernel,
		pid)

	// Chequear el 2do parámetro
	resp, err := http.Post(url, "", nil)
	if err != nil {
		log.Printf("Error al enviar solicitud DUMP_MEMORY al kernel!!: %v", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Kernel respondió con error en syscall DUMP_MEMORY: %s", resp.Status)
		return fmt.Errorf("respuesta no exitosa del kernel: %s", resp.Status)
	}

	return nil
}
