package instructionHandlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func INIT_PROC_Handler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	archivo := Argumentos[0]
	tamanio, err := strconv.ParseUint(Argumentos[1], 10, 32)
	if err != nil {
		return fmt.Errorf("error parsing tamaño: %v", err)
	}
	// Enviar la syscall INIT_PROC a Kernel
	err = enviarSyscallINIT_PROC(archivo, uint(tamanio))
	if err != nil {
		return fmt.Errorf("error enviando syscall INIT_PROC: %v", err)
	}

	valor := interfazProceso.PC + 1
	modificarPC(interfazProceso.PID, valor)

	return nil
}

func enviarSyscallINIT_PROC(archivo string, tamanio uint) error {
	url := fmt.Sprintf("http://%s:%d/syscall/INIT_PROC?archivo=%s&tamanio=%d", variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel, archivo, tamanio)

	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		log.Printf("Error enviando syscall INIT_PROC: %v", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Error en la respuesta de INIT_PROC: %s", resp.Status)
		return fmt.Errorf("error en la respuesta de INIT_PROC: %s", resp.Status)
	}

	return nil
}
