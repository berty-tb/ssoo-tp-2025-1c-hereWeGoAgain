package instructionHandlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func InitProcHandler(Cpu *globals.CPU, interfazProceso *globals.InterfazProceso, Argumentos []string) error {
	archivo := Argumentos[0]
	tamanio, err := strconv.ParseUint(Argumentos[1], 10, 32)
	if err != nil {
		return fmt.Errorf("error parsing tamaño: %v", err)
	}

	go func() {
		err := enviarsyscallinitProc(interfazProceso.PID, archivo, uint(tamanio))
		if err != nil {
			slog.Error(fmt.Sprintf("Error al enviar syscall INIT_PROC: %v", err))
			return
		}
	}()

	(*interfazProceso).PC += 1

	return nil
}

func enviarsyscallinitProc(pid uint, archivo string, tamanio uint) error {
	url := fmt.Sprintf("http://%s:%d/syscall/INIT_PROC?PID=%d&archivo=%s&tamanio=%d", variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel, pid, archivo, tamanio)

	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		slog.Error(fmt.Sprintf("Error enviando syscall INIT_PROC: %v", err))
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Error(fmt.Sprintf("Error en la respuesta de INIT_PROC: %s", resp.Status))
		return fmt.Errorf("error en la respuesta de INIT_PROC: %s", resp.Status)
	}

	return nil
}
