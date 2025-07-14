package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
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

func ConectarKernel() {
	var interfaz = globals.BasicInterfazIO{Name: variables.IOConfig.Name, IP: variables.IOConfig.IpIO, Puerto: variables.IOConfig.PortIO}

	body, err := json.Marshal(interfaz)
	if err != nil {
		slog.Error(fmt.Sprintf("Error codificando información de IO: %s", err.Error()))
		return
	}

	err = EnviarInterfaz(body)
	if err != nil {
		slog.Error(fmt.Sprintf("Error enviando información de IO a Kernel. Ip: %s, Puerto: %d", variables.IOConfig.IpKernel, variables.IOConfig.PortKernel))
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
		slog.Error(fmt.Sprintf("Error: %s", err.Error()))
		return
	}

	slog.Info(fmt.Sprintf("## PID: <%d> - Inicio de IO - Tiempo: <%d>", peticionIO.PID, peticionIO.Time))

	go func() {
		slog.Debug("arranco el timer")
		time.Sleep(time.Duration(peticionIO.Time) * time.Millisecond)
		slog.Debug("terminó el timer e informo al kernel")
		InformarFinIO(peticionIO.PID)
		slog.Info(fmt.Sprintf("## PID: <%d> - Fin de IO", peticionIO.PID))
	}()

	jsonR.RespondWithJSON(w, http.StatusOK, "Fin de IO para PID: "+fmt.Sprint(peticionIO.PID))
}

func InformarFinIO(pid uint) {
	url := fmt.Sprintf("http://%s:%d/finIO?pid=%v", variables.IOConfig.IpKernel, variables.IOConfig.PortKernel, pid)
	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		slog.Error(fmt.Sprintf("Error informando fin de IO a Kernel: %s", err.Error()))
		return
	}
	defer resp.Body.Close()
}

func ManejarSenialFin() {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigs
		slog.Debug(fmt.Sprintf("Señal de finalización recibida (%s). Notificando al Kernel...", sig))

		body, err := json.Marshal(struct {
			Name   string `json:"name"`
			IP     string `json:"ip"`
			Puerto int    `json:"puerto"`
		}{
			Name:   variables.IOConfig.Name,
			IP:     variables.IOConfig.IpIO,
			Puerto: variables.IOConfig.PortIO,
		})

		if err != nil {
			slog.Error(fmt.Sprintf("Error serializando el JSON: %v", err))
			os.Exit(1)
		}

		url := fmt.Sprintf("http://%s:%d/desconectarIO", variables.IOConfig.IpKernel, variables.IOConfig.PortKernel)
		resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
		if err != nil {
			slog.Error(fmt.Sprintf("Error al enviar la solicitud de desconexión al Kernel: %s", err.Error()))
		} else {
			slog.Debug(fmt.Sprintf("Respuesta del Kernel al desconectar IO: %s", resp.Status))
			resp.Body.Close()
		}

		os.Exit(0)
	}()
}
