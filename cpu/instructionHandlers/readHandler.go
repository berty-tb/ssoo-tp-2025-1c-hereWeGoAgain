package instructionHandlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/cpu/cache"
	"github.com/sisoputnfrba/tp-golang/cpu/mmu"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func ReadHandler(Cpu *globals.CPU, interfazProceso *globals.InterfazProceso, Argumentos []string) error {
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

	nroPagina, desplazamiento := mmu.ObtenerNumeroDePagina(uint(direccionLog))

	var valorLeido []byte
	var direccionFisica uint
	cacheMiss := false
	if cache.CacheCPU.EstaHabilitada() { // Si la cache está habilitada
		valorLeido, err = cache.CacheCPU.LeerEntrada(nroPagina, desplazamiento, uint(tamanio))
		if err == cache.ErrEntradaAusenteEnCache {
			cacheMiss = true
			direccionFisica, err = mmu.TraducirDireccion(interfazProceso.PID, uint(direccionLog))
			if err != nil {
				return fmt.Errorf("error traduciendo dirección lógica: %v", err)
			}

			valorLeido, err = enviarSolicitudDeLectura(interfazProceso.PID, direccionFisica, uint(tamanio))
			if err != nil {
				return fmt.Errorf("error leyendo memoria: %v", err)
			}

			err = cache.CacheCPU.ActualizarEntradaCompleta(nroPagina, direccionFisica-desplazamiento)
			if err != nil {
				return fmt.Errorf("error actualizando entrada de caché: %v", err)
			}

		}
	} else { // Si la caché está deshabilitada
		direccionFisica, err = mmu.TraducirDireccion(interfazProceso.PID, uint(direccionLog))
		if err != nil {
			return fmt.Errorf("error traduciendo dirección lógica: %v", err)
		}

		valorLeido, err = enviarSolicitudDeLectura(interfazProceso.PID, direccionFisica, uint(tamanio))
		if err != nil {
			return fmt.Errorf("error leyendo memoria: %v", err)
		}
	}

	if !cacheMiss {
		log.Printf("PID: %d - Acción: LEER CACHE - Pagina: %d - Valor: %s", interfazProceso.PID, nroPagina, valorLeido)
	}
	log.Printf("PID: %d - Acción: LEER - Dirección Física: %d - Valor: %s", interfazProceso.PID, direccionFisica, string(valorLeido))

	(*interfazProceso).PC += 1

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
	errDecodificacion := json.NewDecoder(resp.Body).Decode(&respuesta)
	if errDecodificacion != nil {
		log.Printf("Error decodificando la respuesta JSON: %v", err)
		return nil, err
	}

	return []byte(respuesta.Valor), nil
}
