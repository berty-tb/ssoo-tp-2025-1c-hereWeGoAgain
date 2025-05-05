package instructionHandlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func ReadHandler(Cpu *globals.CPU, interfazProceso globals.InterfazProceso, Argumentos []string) error {
	direccionLogica := Argumentos[0]
	tamaniostr := Argumentos[1]

	direccionLog, err := strconv.ParseUint(direccionLogica, 10, 32)

	if err != nil {
		return fmt.Errorf("error parsing dirección lógica: %v", err)
	}

	tamanio, err := strconv.ParseUint(tamaniostr, 10, 32)

	if err != nil {
		return fmt.Errorf("error parsing tamaño: %v", err)
	}

	direccionFisica, err := funciones.SolicitarDireccionFisica(interfazProceso.PID, uint(direccionLog))
	if err != nil {
		return fmt.Errorf("error traduciendo dirección lógica: %v", err)
	}

	valorLeido, err := enviarSolicitudDeLectura(interfazProceso.PID, direccionFisica, uint(tamanio))
	if err != nil {
		return fmt.Errorf("error escribiendo en memoria: %v", err)
	}

	valor := interfazProceso.PC + 1
	modificarPC(interfazProceso.PID, valor)

	// log obligatorio
	log.Printf("PID: <%d> - Acción: LEER - Dirección Física: <%d> - Valor: <%s>", interfazProceso.PID, direccionFisica, string(valorLeido))
	return nil
}

func enviarSolicitudDeLectura(PID uint, direccionFisica uint, tamanio uint) ([]byte, error) {
	url := fmt.Sprintf("http://%s:%d/lectura?PID=%d&direccionFisica=%d&tamanio=%d", variables.CPUConfig.IpMemory, variables.CPUConfig.PortMemory, PID, direccionFisica, tamanio)

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Error enviando solicitud de lectura: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Error en la respuesta de lectura: %s", resp.Status)
		return nil, fmt.Errorf("error en la respuesta de lectura: %s", resp.Status)
	}

	var respuesta struct {
		Valor string `json:"valor"`
	}
	err_decodificacion := json.NewDecoder(resp.Body).Decode(&respuesta)
	if err_decodificacion != nil {
		log.Printf("Error decodificando la respuesta JSON: %v", err)
		return nil, err
	}

	return []byte(respuesta.Valor), nil
}
