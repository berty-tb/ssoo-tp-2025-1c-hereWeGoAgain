package funciones

import (
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"io"
	"log"
	"net/http"
)

func SolicitarDireccionFisica(pid uint, direccionLogica uint) (uint, error) {
	url := fmt.Sprintf("http://%s:%d/resolverDireccionFisica?PID=%d&direccionLogica=%d",
		variables.CPUConfig.IpMemory,
		variables.CPUConfig.PortMemory,
		pid,
		direccionLogica)

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Error al solicitar resolución de dirección física: %v", err)
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("memoria respondió error: %s", string(body))
	}

	var direccionFisica uint
	if err := json.NewDecoder(resp.Body).Decode(&direccionFisica); err != nil {
		return 0, fmt.Errorf("error al decodificar respuesta: %v", err)
	}

	return direccionFisica, nil
}
