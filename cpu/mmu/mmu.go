package mmu

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/tlb"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
)

func TraducirDireccion(pid uint, direccionLogica uint) (uint, error) {
	nroPagina, desplazamiento := ObtenerNumeroDePagina(direccionLogica)

	// Verifica si la TLB está habilitada antes de consultarla
	if variables.TLB.EstaHabilitada() {
		if frame, resultado := variables.TLB.BuscarEntrada(nroPagina); resultado == tlb.TLBHit {
			log.Printf("PID: %d - TLB HIT - Pagina: %d", pid, nroPagina)
			return frame*uint(variables.PageSize) + desplazamiento, nil
		}

		log.Printf("PID: %d - TLB MISS - Pagina: %d", pid, nroPagina)
	}

	// Si no hay TLB o está deshabilitada, consulta a memoria
	frame, err := SolicitarDireccionFisica(pid, direccionLogica)
	if err != nil {
		return 0, err
	}

	log.Printf("PID: %d - OBTENER MARCO - Pagina: %d - Marco %d", pid, nroPagina, frame)

	// Solo agrega a la TLB si está habilitada
	if variables.TLB.EstaHabilitada() {
		variables.TLB.AgregarEntrada(nroPagina, frame)
	}

	return frame*uint(variables.PageSize) + desplazamiento, nil
}

func ObtenerNumeroDePagina(direccionLogica uint) (nroPagina uint, desplazamiento uint) {
	nroPag := direccionLogica / uint(variables.PageSize)
	desp := direccionLogica % uint(variables.PageSize)
	return nroPag, desp
}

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
