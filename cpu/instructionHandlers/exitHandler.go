package instructionHandlers

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func ExitHandler(Cpu *globals.CPU, interfazProceso *globals.InterfazProceso, Argumentos []string) error {
	err := realizarSyscallExit(interfazProceso.PID)
	if err != nil {
		return fmt.Errorf("error al realizar la syscall exit: %w", err)
	}

	(*interfazProceso).PC += 1

	return nil
}

func realizarSyscallExit(pid uint) error {
	url := fmt.Sprintf("http://%v:%v/syscall/EXIT?PID=%d",
		variables.CPUConfig.IpKernel,
		variables.CPUConfig.PortKernel,
		pid,
	)

	resp, err := http.Post(url, "application/json", nil)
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
