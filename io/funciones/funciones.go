package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sisoputnfrba/tp-golang/io/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func AsignarNombreInterfaz(name string) string {
	if name == "" {
		log.Fatal("El nombre de la interfaz no puede estar vacío")
	}
	return name
}

func ConectarKernel(name string) {
	var interfaz = globals.BasicInterfazIO{Name: name, IP: variables.IOConfig.IpIO, Puerto: variables.IOConfig.PortIO}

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

	time.Sleep(time.Duration(peticionIO.Time) * time.Millisecond)

	log.Printf("caca de vaca")
	InformarFinIO(peticionIO.PID)

	jsonR.RespondWithJSON(w, http.StatusOK, "Fin de IO para PID: "+fmt.Sprint(peticionIO.PID))
}

func InformarFinIO(pid uint) {
	url := fmt.Sprintf("http://%s:%d/finIO?pid=%v", variables.IOConfig.IpKernel, variables.IOConfig.PortKernel, pid)
	log.Printf("caca de vaca 2")

	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		log.Printf("Error informando fin de IO a Kernel: %s", err.Error())
		return
	}
	log.Printf("caca de vaca 3")
	defer resp.Body.Close()
	log.Printf("## PID: <%d> - Fin de IO", pid)
}

func ManejarSenialFin(nameOK string) { // habría que implementarlo también para las instancias de cpu ??
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigs
		log.Println("Señal de finalización recibida. Notificando al Kernel...")

		body, _ := json.Marshal(map[string]string{"name": nameOK})
		url := fmt.Sprintf("http://%s:%d/?name=%s", variables.IOConfig.IpKernel, variables.IOConfig.PortKernel, nameOK)
		resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
		if err != nil {
			log.Printf("Error notificando al Kernel: %v", err)
		} else {
			log.Printf("Respuesta del Kernel al desconectar IO: %s", resp.Status)
			resp.Body.Close()
		}

		log.Println("IO finalizando de manera controlada")
		os.Exit(0)
	}() // el () es para ejecutar la función inmediatamente
}
