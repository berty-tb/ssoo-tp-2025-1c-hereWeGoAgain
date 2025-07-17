package instructionHandlers

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func DumpMemoryHandler(Cpu *globals.CPU, interfazProceso *globals.InterfazProceso, Argumentos []string) error {

	procesoCopia := *interfazProceso
	go func(p globals.InterfazProceso) {
		err := realizarSyscallDumpMemory(p)
		if err != nil {
			slog.Error(fmt.Sprintf("Error al realizar syscall DUMP MEMORY: %v", err))
		}
	}(procesoCopia)

	interfazProceso.PC += 1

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
		slog.Error(fmt.Sprintf("Error al enviar solicitud DUMP_MEMORY al kernel!!: %v", err))
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Error(fmt.Sprintf("Kernel respondió con error en syscall DUMP_MEMORY: %s", resp.Status))
		return fmt.Errorf("respuesta no exitosa del kernel: %s", resp.Status)
	}

	return nil
}
