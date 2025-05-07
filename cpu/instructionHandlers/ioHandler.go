package instructionHandlers

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

// IOHandler maneja la syscall IO con los argumentos recibidos por el proceso.
func IOHandler(cpu *globals.CPU, proceso globals.InterfazProceso, args []string) error {
	if len(args) < 2 {
		return errors.New("la syscall IO requiere al menos 2 argumentos: dispositivo y tiempo")
	}

	dispositivo := args[0]
	tiempo, err := parsearTiempo(args[1])
	if err != nil {
		return fmt.Errorf("tiempo inválido para syscall IO: %w", err)
	}

	if err := realizarSyscallIO(dispositivo, tiempo, proceso); err != nil {
		return fmt.Errorf("fallo al realizar syscall IO: %w", err)
	}

	nuevoPC := proceso.PC + 1
	if err := modificarPC(proceso.PID, nuevoPC); err != nil {
		return fmt.Errorf("fallo al modificar el PC del proceso: %w", err)
	}

	return nil
}

func parsearTiempo(valor string) (uint, error) {
	tiempo, err := strconv.Atoi(valor)
	if err != nil || tiempo < 0 {
		return 0, errors.New("debe ser un entero positivo")
	}
	return uint(tiempo), nil
}

// realizarSyscallIO construye y envía la solicitud HTTP de syscall IO al Kernel.
func realizarSyscallIO(dispositivo string, tiempo uint, proceso globals.InterfazProceso) error {
	url := fmt.Sprintf(
		"http://%s:%d/syscall/IO?dispositivo=%s&tiempo=%d&PID=%d",
		variables.CPUConfig.IpKernel,
		variables.CPUConfig.PortKernel,
		dispositivo,
		tiempo,
		proceso.PID,
	)

	resp, err := http.Post(url, "", nil)
	if err != nil {
		log.Printf("Error al enviar solicitud IO al kernel: %v", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Kernel respondió con error en syscall IO: %s", resp.Status)
		return fmt.Errorf("respuesta no exitosa del kernel: %s", resp.Status)
	}

	return nil
}
