package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func ConectarKernel() {
	interfaz := globals.InterfazCPU{
		IP:     variables.CPUConfig.IpCPU,
		Puerto: variables.CPUConfig.PortCPU,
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

// Enviar informacion al kernel
func EnviarInterfaz(body []byte) error {
	url := fmt.Sprintf("http://%s:%d/conectarInterfaz", variables.CPUConfig.IpKernel, variables.CPUConfig.PortKernel)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("error enviando información de CPU a Kernel: %w", err)
	}

	defer resp.Body.Close()

	log.Printf("Respuesta de Kernel: %s", resp.Status)
	return nil
}

func RecibirInstruccionDeKernel(w http.ResponseWriter, r *http.Request) {
	var datos globals.DatosProceso
	err := json.NewDecoder(r.Body).Decode(&datos)
	if err != nil {
		http.Error(w, "Error decodificando JSON", http.StatusBadRequest)
		return
	}

	// fmt.Printf("Recibido PID: %d, PC: %d\n", datos.PID, datos.PC)

	// TODO: solicitar siguiente instruccion a memoria y ejecutar

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Proceso recibido"))
}
