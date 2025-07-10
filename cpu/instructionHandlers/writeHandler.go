package instructionHandlers

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/cache"
	"github.com/sisoputnfrba/tp-golang/cpu/mmu"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func WriteHandler(Cpu *globals.CPU, interfazProceso *globals.InterfazProceso, Argumentos []string) error {
	direccionLogica := Argumentos[0]
	datos := Argumentos[1]

	direccionLog, err := strconv.ParseUint(direccionLogica, 10, 32)
	if err != nil {
		return fmt.Errorf("error parsing dirección lógica: %v", err)
	}

	nroPagina, desplazamiento := mmu.ObtenerNumeroDePagina(uint(direccionLog))
	var direccionFisica uint
	cacheHit := false

	if cache.CacheCPU.EstaHabilitada() {
		err = cache.CacheCPU.ActualizarEntradaParcialmente(nroPagina, desplazamiento, []byte(datos))
		if err == nil {
			cacheHit = true
		} else if err == cache.ErrEntradaAusenteEnCache {
			direccionFisica, err = mmu.TraducirDireccion((*interfazProceso).PID, uint(direccionLog))
			if err != nil {
				return fmt.Errorf("error traduciendo dirección lógica: %v", err)
			}

			log.Printf(strconv.Itoa(int(direccionFisica)))

			err = enviarSolicitudDeEscritura((*interfazProceso).PID, direccionFisica, []byte(datos))
			if err != nil {
				return fmt.Errorf("error enviando solicitud de escritura: %v", err)
			}

			err = cache.CacheCPU.ActualizarEntradaCompleta(nroPagina, direccionFisica-desplazamiento)
			if err != nil {
				return fmt.Errorf("error actualizando entrada de caché: %v", err)
			}
		} else {
			return fmt.Errorf("error accediendo a la caché: %v", err)
		}
	} else {
		direccionFisica, err = mmu.TraducirDireccion((*interfazProceso).PID, uint(direccionLog))
		if err != nil {
			return fmt.Errorf("error traduciendo dirección lógica: %v", err)
		}

		log.Printf(strconv.Itoa(int(direccionFisica)))

		err = enviarSolicitudDeEscritura((*interfazProceso).PID, direccionFisica, []byte(datos))
		if err != nil {
			return fmt.Errorf("error enviando solicitud de escritura: %v", err)
		}
	}

	if !cacheHit {
		log.Printf("PID: %d - Acción: ESCRIBIR - Dirección Física: %d - Valor: %s", interfazProceso.PID, direccionFisica, datos)
	}
	(*interfazProceso).PC += 1
	return nil
}

func enviarSolicitudDeEscritura(PID uint, direccionFisica uint, valor []byte) error {
	url := fmt.Sprintf("http://%s:%d/escritura?PID=%d&direccionFisica=%d",
		variables.CPUConfig.IpMemory,
		variables.CPUConfig.PortMemory,
		PID,
		direccionFisica,
	)

	log.Printf("DEBUG - Enviando escritura - PID: %d, Dirección Física: %d, Valor: %s", PID, direccionFisica, string(valor))

	resp, err := http.Post(url, "application/octet-stream", bytes.NewBuffer(valor))
	if err != nil {
		log.Printf("Error enviando solicitud de escritura: %v", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("Error en respuesta de escritura: %s - Detalles: %s", resp.Status, string(bodyBytes))
		return fmt.Errorf("error en respuesta de escritura: %s", resp.Status)
	}

	return nil
}
