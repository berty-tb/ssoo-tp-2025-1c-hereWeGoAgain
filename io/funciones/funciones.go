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
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func AsignarNombreInterfaz(name string) string {
	if name == "" {
		log.Fatal("el nombre de la interfaz no puede estar vacío")
		return ""
	}

	return name
}

// Conectar a Kernel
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
		jsonR.RespondWithError(w, http.StatusBadRequest, "Error al decodificar la petición")
		log.Printf("Error: %s", err.Error())
		return
	}

	log.Printf("## PID: <%d> - Inicio de IO - Tiempo: <%d>", peticionIO.PID, peticionIO.Time)

	// Simula el tiempo de IO
	time.Sleep(time.Duration(peticionIO.Time) * time.Millisecond)

	InformarFinIO(peticionIO.PID)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Petición registrada correctamente"))
}

// Informa al kernel el fin de la IO -- Ver endpoint en kernel
func InformarFinIO(pid uint) {
	body, err := json.Marshal(map[string]uint{"pid": pid})
	if err != nil {
		log.Printf("Error codificando mensaje de fin de IO: %s", err.Error())
		return
	}

	url := fmt.Sprintf("http://%s:%d/finIO", variables.IOConfig.IpKernel, variables.IOConfig.PortKernel)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Error informando fin de IO a Kernel: %s", err.Error())
		return
	}
	defer resp.Body.Close()
	log.Printf("## PID: <%d> - Fin de IO", pid)
	log.Printf("Notificación de fin de IO enviada al Kernel. Respuesta: %s", resp.Status)
}
