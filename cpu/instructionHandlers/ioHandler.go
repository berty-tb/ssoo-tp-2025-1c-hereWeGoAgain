package instructionHandlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func IOHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	if len(Argumentos) < 2 {
		return fmt.Errorf("argumentos insuficientes para la syscall IO")
	}

	dispositivo := Argumentos[0]
	tiempo, err := strconv.Atoi(Argumentos[1])
	if err != nil {
		return fmt.Errorf("error al convertir el tiempo: %v", err)
	}

	err = enviarSyscallIO(dispositivo, uint(tiempo), interfazProceso)
	if err != nil {
		return fmt.Errorf("error al enviar syscall IO: %v", err)
	}

	valor := interfazProceso.PC + 1
	modificarPC(interfazProceso.PID, valor)
	return nil
}

func enviarSyscallIO(dispositivo string, tiempo uint, interfazProceso globals.InterfazProceso) error {
	url := fmt.Sprintf("http://%s:%d/syscall/IO?dispositivo=%s&tiempo=%d&PID=%d&PC=%d", variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel, dispositivo, tiempo, interfazProceso.PID, interfazProceso.PC)

	resp, err := http.Post(url, "application/octet-stream", nil)
	if err != nil {
		log.Printf("Error enviando solicitud de IO: %v", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Error en la respuesta de IO: %s", resp.Status)
		return fmt.Errorf("error en la respuesta de IO: %s", resp.Status)
	}

	return nil
}
