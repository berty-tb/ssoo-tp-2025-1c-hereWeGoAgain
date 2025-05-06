package funciones

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"log"
	"net/http"
)

func EnviarSolicitudIO(modulo globals.InterfazIO, pid uint, tiempo int) {
	body, err := json.Marshal(map[string]interface{}{
		"PID":  pid,
		"Time": tiempo,
	})

	if err != nil {
		log.Printf("Error al serializar la solicitud de IO: %s", err.Error())
		return
	}

	url := fmt.Sprintf("http://%s:%d/peticionIO", modulo.IP, modulo.Puerto)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Error al enviar la solicitud de IO %s: %s", modulo.Name, err.Error())
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		log.Printf("Solicitud de IO enviada correctamente al módulo '%s'", modulo.Name)
	} else {
		log.Printf("Error al enviar la solicitud de IO al módulo '%s': %s", modulo.Name, resp.Status)
	}
}
