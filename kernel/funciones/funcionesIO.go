package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"io"
	"log"
	"net/http"
)

func EnviarSolicitudIO(modulo globals.InterfazIO, pid uint, tiempo int) error {
	if pid < 0 || tiempo < 0 {
		return fmt.Errorf("parámetros inválidos: pid=%d, tiempo=%d", pid, tiempo)
	}
	if modulo.IP == "" || modulo.Puerto < 0 {
		return fmt.Errorf("módulo IO sin IP o puerto válido: %+v", modulo)
	}

	body, err := json.Marshal(map[string]interface{}{
		"PID":  pid,
		"Time": tiempo,
	})
	if err != nil {
		log.Printf("Error al serializar la solicitud de IO: %s", err.Error())
		return err
	}

	url := fmt.Sprintf("http://%s:%d/peticionIO", modulo.IP, modulo.Puerto)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Error al enviar la solicitud de IO %s: %s", modulo.Name, err.Error())
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("Solicitud de IO enviada correctamente al módulo '%s'", modulo.Name)
		return nil
	} else {
		errorBody, _ := io.ReadAll(resp.Body)
		log.Printf("Error al enviar la solicitud de IO al módulo '%s': %s. Detalle: %s", modulo.Name, resp.Status, string(errorBody))
		return fmt.Errorf("status: %s, detalle: %s", resp.Status, string(errorBody))
	}
}

func IOExiste(io string) bool {
	_, existe := variables.IOs[io]
	return existe
}
