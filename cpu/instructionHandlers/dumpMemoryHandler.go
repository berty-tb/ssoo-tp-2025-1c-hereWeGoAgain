package instructionHandlers

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func DumpMemoryHandler(Cpu *globals.CPU, interfazProceso *globals.InterfazProceso, Argumentos []string) error {
	log.Printf("Ejecutando DUMP_MEMORY...")

	err := realizarSyscallDumpMemory(*interfazProceso)
	if err != nil {
		return fmt.Errorf("error al realizar la syscall dump_memory")
	}

	(*interfazProceso).PC += 1

	return nil
}

func realizarSyscallDumpMemory(interfazProceso globals.InterfazProceso) error {
	pid := interfazProceso.PID

	url := fmt.Sprintf("http://%v:%v/syscall/DUMP_MEMORY?PID=%v",
		variables.CPUConfig.IpKernel,
		variables.CPUConfig.PortKernel,
		pid)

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
