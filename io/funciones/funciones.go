package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/io/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func AsignarNombreInterfaz(name string) string {
	if name == "" {
		log.Fatal("el nombre de la interfaz no puede estar vacío")
		return ""
	}

	return name
}

// Conectar a kernel
func ConectarKernel(name string) {
	var interfaz = globals.InterfazIO{Name: name, IP: variables.IOConfig.IpIO, Puerto: variables.IOConfig.PortIO}

	body, err := json.Marshal(interfaz)
	if err != nil {
		log.Printf("Error codificando información de IO: %s", err.Error())
		return
	}

	err = EnviarInterfaz(body)
	if err != nil {
		log.Printf("Error enviando información de IO a Kernel. Ip: %s, Puerto: %d", variables.IOConfig.IpKernel, variables.IOConfig.PortKernel)
		return
	}

}

func EnviarInterfaz(body []byte) error {
	url := fmt.Sprintf("http://%s:%d/conectarInterfaz", variables.IOConfig.IpKernel, variables.IOConfig.PortKernel)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("error enviando información de IO a Kernel: %w", err)
	}

	defer resp.Body.Close()

	log.Printf("Respuesta de Kernel: %s", resp.Status)
	return nil
}

func HandleKernelRequests(w http.ResponseWriter, r *http.Request) {
	var peticionIO globals.PeticionIO
	err := json.NewDecoder(r.Body).Decode(&peticionIO)
	if err != nil {
		http.Error(w, "Error al decodificar la petición", http.StatusBadRequest)
		log.Printf("Error: %s", err.Error())
		return
	}

	log.Printf("## PID: <%d> - Inicio de IO - Tiempo: <%d>", peticionIO.PID, peticionIO.Time)

	// Simula el timpo de IO
	time.Sleep(time.Duration(peticionIO.Time) * time.Millisecond)

	log.Printf("## PID: <%d> - Fin de IO", peticionIO.PID)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Petición registrada correctamente"))
}
