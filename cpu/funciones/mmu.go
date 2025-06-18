package funciones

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

	// Primero busca en la TLB
	if frame, resultado := variables.TLB.BuscarEntrada(nroPagina); resultado == tlb.TLBHit {
		log.Printf("PID: %d - TLB HIT - Pagina: %d", pid, nroPagina)
		return frame*uint(variables.PageSize) + desplazamiento, nil
	}

	// Si hay TLB Miss, la pide a memoria
	log.Printf("PID: %d - TLB MISS - Pagina: %d", pid, nroPagina)
	frame, err := SolicitarDireccionFisica(pid, direccionLogica)
	if err != nil {
		return 0, err
	}

	log.Printf("PID: %d - OBTENER MARCO - Pagina: %d - Marco %d", pid, nroPagina, frame)

	// Agrega la entrada a la TLB
	variables.TLB.AgregarEntrada(nroPagina, frame)

	return frame*uint(variables.PageSize) + desplazamiento, nil
}

func ObtenerNumeroDePagina(direccionLogica uint) (nro_pagina uint, desplazamiento uint) {
	nro_pag := direccionLogica / uint(variables.PageSize)
	desp := direccionLogica % uint(variables.PageSize)
	return nro_pag, desp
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
