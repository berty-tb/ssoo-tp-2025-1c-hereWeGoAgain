package instructionHandlers

import (
	"fmt"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
)

func modificarPC(PID uint, valor uint) error {
	url := fmt.Sprintf("http://%s:%d/modificarPC?PID=%d?Valor=%d", variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel, PID, valor)

	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		return fmt.Errorf("error enviando solicitud de modificar PC: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("error en la respuesta de modificar PC: %s", resp.Status)
	}
	return nil
}
