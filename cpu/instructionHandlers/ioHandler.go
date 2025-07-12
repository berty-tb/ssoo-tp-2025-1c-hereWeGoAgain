package instructionHandlers

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

// IOHandler maneja la syscall IO con los argumentos recibidos por el proceso.
func IOHandler(cpu *globals.CPU, proceso *globals.InterfazProceso, args []string) error {
	if len(args) < 2 {
		return errors.New("la syscall IO requiere al menos 2 argumentos: dispositivo y tiempo")
	}

	dispositivo := args[0]
	tiempo, err := parsearTiempo(args[1])
	if err != nil {
		return fmt.Errorf("tiempo inválido para syscall IO: %w", err)
	}

	procesoCopia := *proceso
	go func(p globals.InterfazProceso) {
		err := realizarSyscallIO(dispositivo, tiempo, p)
		if err != nil {
			slog.Error(fmt.Sprintf("Error al realizar syscall IO: %v", err))
		}
	}(procesoCopia)

	proceso.PC += 1

	return nil
}

func parsearTiempo(valor string) (uint, error) {
	tiempo, err := strconv.Atoi(valor)
	if err != nil || tiempo < 0 {
		return 0, errors.New("debe ser un entero positivo")
	}
	return uint(tiempo), nil
}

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
		slog.Error(fmt.Sprintf("Error al enviar solicitud IO al kernel: %v", err))
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Error(fmt.Sprintf("Kernel respondió con error en syscall IO: %s", resp.Status))
		return fmt.Errorf("respuesta no exitosa del kernel: %s", resp.Status)
	}

	return nil
}
