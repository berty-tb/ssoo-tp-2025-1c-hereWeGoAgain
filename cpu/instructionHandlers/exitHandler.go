package instructionHandlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"log"
	"net/http"
)

func ExitHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	err := realizarSyscallExit(interfazProceso)
	if err != nil {
		return fmt.Errorf("Error al realizar la syscall exit")
	}

	nuevoPC := interfazProceso.PC + 1
	if err := modificarPC(interfazProceso.PID, nuevoPC); err != nil {
		return fmt.Errorf("fallo al modificar el PC del proceso: %w", err)
	}

	return nil
}

func realizarSyscallExit(interfazProceso globals.InterfazProceso) error {
	url := fmt.Sprintf("https://%v:%v/syscalls/EXIT?PID=%v",
		variables.CPUConfig.IpKernel,
		variables.CPUConfig.PortKernel,
		interfazProceso)

	// Chequear el 2do parámetro
	resp, err := http.Post(url, "", nil)
	if err != nil {
		log.Printf("Error al enviar solicitud EXIT al kernel: %v", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Kernel respondió con error en syscall EXIT: %s", resp.Status)
		return fmt.Errorf("respuesta no exitosa del kernel: %s", resp.Status)
	}

	return nil
}
