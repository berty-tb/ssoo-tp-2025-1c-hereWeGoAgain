package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func VerificarEIniciar() {
	if len(os.Args) < 2 {
		fmt.Println("Debe pasar el identificador del CPU para el inicio de este módulo. Uso: ./programa <id_cpu>")
		log.Fatal("Falta pasar el identificador del CPU para iniciar el módulo")
	}
}

func ConectarKernel(id string) {
	interfaz := globals.InterfazCPU{
		IP:     variables.CPUConfig.IpCPU,
		Puerto: variables.CPUConfig.PortCPU,
		ID:     id,
	}

	body, err := json.Marshal(interfaz)
	if err != nil {
		log.Printf("Error codificando información de CPU: %s", err.Error())
		return
	}

	err = EnviarInterfaz(body)
	if err != nil {
		log.Printf("Error enviando información de CPU a Kernel. Ip: %s, Puerto: %d",
			variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel)
		return
	}

}

// EnviarInterfaz Enviar informacion al kernel
func EnviarInterfaz(body []byte) error {
	url := fmt.Sprintf("http://%s:%d/conectarInterfazCPU", variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("error enviando información de CPU a Kernel: %w", err)
	}

	defer resp.Body.Close()

	log.Printf("Respuesta de Kernel: %s", resp.Status)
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
