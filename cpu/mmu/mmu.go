package mmu

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/tlb"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
)

func TraducirDireccion(pid uint, direccionLogica uint) (uint, error) {
	nroPagina, desplazamiento := ObtenerNumeroDePagina(direccionLogica)

	if tlb.TLBCpu.EstaHabilitada() {
		if frame, resultado := tlb.TLBCpu.BuscarEntrada(nroPagina); resultado == tlb.TLBHit {
			slog.Info(fmt.Sprintf("PID: %d - TLB HIT - Pagina: %d", pid, nroPagina))
			return frame*uint(variables.PageSize) + desplazamiento, nil
		}

		slog.Info(fmt.Sprintf("PID: %d - TLB MISS - Pagina: %d", pid, nroPagina))
	}

	frame, err := solicitarFrame(pid, direccionLogica)
	if err != nil {
		return 0, err
	}

	slog.Debug(fmt.Sprintf("PID: %d - OBTENER MARCO - Pagina: %d - Marco %d", pid, nroPagina, frame))

	if tlb.TLBCpu.EstaHabilitada() {
		tlb.TLBCpu.AgregarEntrada(nroPagina, frame)
	}

	return frame*uint(variables.PageSize) + desplazamiento, nil
}

func ObtenerNumeroDePagina(direccionLogica uint) (nroPagina uint, desplazamiento uint) {
	nroPag := direccionLogica / uint(variables.PageSize)
	desp := direccionLogica % uint(variables.PageSize)
	return nroPag, desp
}

func solicitarFrame(pid uint, direccionLogica uint) (uint, error) {
	url := fmt.Sprintf("http://%s:%d/marco?PID=%d&direccionLogica=%d",
		variables.CPUConfig.IpMemory,
		variables.CPUConfig.PortMemory,
		pid,
		direccionLogica)

	resp, err := http.Get(url)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al solicitar frame a memoria: %v", err))
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("memoria respondió error: %s", string(body))
	}

	var frame uint
	if err := json.NewDecoder(resp.Body).Decode(&frame); err != nil {
		return 0, fmt.Errorf("error al decodificar respuesta: %v", err)
	}

	return frame, nil
}
