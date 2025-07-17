package cache

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/mmu"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"sync"
	"time"
)

var CacheCPU Cache

type EntradaCache struct {
	Pagina    uint
	Contenido []byte
	R         bool // Bit de referencia
	M         bool // Bit modificado, para CLOCK-M
}

type Cache struct {
	Entradas  []EntradaCache
	Capacidad int
	Reemplazo string
	Puntero   int
	PID       uint
	Mutex     sync.Mutex
}

var ErrCacheDeshabilitada = errors.New("la caché está deshabilitada")
var ErrEntradaAusenteEnCache = errors.New("la entrada no está presente en caché")

func (c *Cache) EstaHabilitada() bool {
	c.Mutex.Lock()
	defer c.Mutex.Unlock()
	return c.Capacidad > 0
}

func (c *Cache) logCache() {
	var contenido []string
	for i := 0; i < c.Capacidad; i++ {
		if i < len(c.Entradas) {
			contenido = append(contenido, fmt.Sprintf("Pag %d", c.Entradas[i].Pagina))
		} else {
			contenido = append(contenido, "-")
		}
	}
	slog.Debug(fmt.Sprintf("PID: %v - Cache Estado: %v", c.PID, contenido))
}

func (c *Cache) LeerEntrada(pagina uint, desplazamiento uint, tamanio uint) ([]byte, error) {
	if !c.EstaHabilitada() {
		slog.Debug(fmt.Sprintf("PID %v - La cache está deshabilitada", c.PID))
		return nil, ErrCacheDeshabilitada
	}

	for i, entrada := range c.Entradas {
		if entrada.Pagina == pagina {
			c.Entradas[i].R = true

			slog.Info(fmt.Sprintf("PID: %v - Cache Hit - Pagina: %v", c.PID, pagina))

			time.Sleep(time.Millisecond * time.Duration(variables.CPUConfig.CacheDelay))

			if desplazamiento+tamanio > uint(len(entrada.Contenido)) {
				slog.Error(fmt.Sprintf("PID: %v - Lectura fallida por exceso de fin de página", c.PID))
				return nil, ErrEntradaAusenteEnCache
			}

			lectura := make([]byte, tamanio)
			copy(lectura, entrada.Contenido[desplazamiento:desplazamiento+tamanio])

			return lectura, nil
		}
	}

	slog.Info(fmt.Sprintf("PID: %v - Cache Miss - Pagina: %v", c.PID, pagina))
	return nil, ErrEntradaAusenteEnCache
}

func (c *Cache) ActualizarEntradaParcialmente(pagina uint, desplazamiento uint, contenido []byte) error {
	if !c.EstaHabilitada() {
		return ErrCacheDeshabilitada
	}

	for i, entrada := range c.Entradas {
		if entrada.Pagina == pagina {
			if desplazamiento+uint(len(contenido)) > uint(len(entrada.Contenido)) {
				return fmt.Errorf("el contenido excede el tamaño de la entrada")
			}

			c.Entradas[i].R = true
			c.Entradas[i].M = true

			time.Sleep(time.Millisecond * time.Duration(variables.CPUConfig.CacheDelay))

			copy(c.Entradas[i].Contenido[desplazamiento:], contenido)

			slog.Info(fmt.Sprintf("PID: %v - Cache Hit - Pagina: %v", c.PID, pagina))
			return nil
		}
	}

	slog.Info(fmt.Sprintf("PID: %v - Cache Miss - Pagina: %v", c.PID, pagina))
	return ErrEntradaAusenteEnCache
}

func (c *Cache) ActualizarEntradaCompleta(pagina uint, direccionFisica uint) error {
	if !c.EstaHabilitada() {
		return nil
	}

	slog.Debug(fmt.Sprintf("PID: %v - Cache - Solicitando contenido de página %v", c.PID, pagina))

	contenido, err := SolicitarContenidoDePagina(c.PID, direccionFisica)

	if err != nil {
		return fmt.Errorf("error al solicitar contenido de página: %s", err.Error())
	}

	slog.Debug(fmt.Sprintf("PID: %v - Cache - Contenido recibido para página %v", c.PID, pagina))

	c.agregarEntrada(pagina, contenido)

	slog.Info(fmt.Sprintf("PID: %v - Cache Add - Página: %v", c.PID, pagina))

	return nil
}

func SolicitarContenidoDePagina(pid uint, direccionFisica uint) ([]byte, error) {
	url := fmt.Sprintf(
		"http://%v:%v/lecturaCompleta?PID=%d&direccionFisica=%d",
		variables.CPUConfig.IpMemory,
		variables.CPUConfig.PortMemory,
		pid,
		direccionFisica,
	)

	resp, err := variables.CPUClient.Get(url)

	if err != nil {
		return nil, fmt.Errorf("error en request a Memoria: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer respuesta de Memoria: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("memoria devolvió %d: %s", resp.StatusCode, string(body))
	}

	if len(body) != variables.PageSize {
		slog.Error(fmt.Sprintf("PID: %d - Advertencia: se esperaba una página de %d bytes, pero se recibieron %d bytes", pid, variables.PageSize, len(body)))
		return nil, fmt.Errorf("tamaño incorrecto de página recibida")
	}

	return body, nil
}

func (c *Cache) agregarEntrada(pagina uint, contenido []byte) {
	if len(c.Entradas) >= c.Capacidad {
		indice := c.eliminarEntrada()
		c.Mutex.Lock()
		c.Entradas = slices.Insert(c.Entradas, int(indice), EntradaCache{
			Pagina:    pagina,
			Contenido: contenido,
			R:         true,
			M:         false,
		})
		c.Mutex.Unlock()
	} else {
		c.Mutex.Lock()
		c.Entradas = append(c.Entradas, EntradaCache{
			Pagina:    pagina,
			Contenido: contenido,
			R:         true,
			M:         false,
		})
		c.Mutex.Unlock()
	}

	c.logCache() // Mostrar el estado de la caché
}

func (c *Cache) eliminarEntrada() uint {
	var entradaEliminada *EntradaCache
	var indiceEliminado uint

	switch c.Reemplazo {
	case "CLOCK":
		entradaEliminada, indiceEliminado = c.Clock()
	case "CLOCK-M":
		entradaEliminada, indiceEliminado = c.ClockM()
	}

	if entradaEliminada == nil {
		slog.Error(fmt.Sprintf("No se pudo encontrar una entrada a eliminar"))
		return 0
	}

	if entradaEliminada.M {
		err := c.EnviarActualizacionDePagina(entradaEliminada.Pagina, entradaEliminada.Contenido)
		if err != nil {
			slog.Error(fmt.Sprintf("Error al enviar página modificada a Memoria (PID: %v, Pagina: %v): %v", c.PID, entradaEliminada.Pagina, err))
		}
	}

	if int(indiceEliminado) >= len(c.Entradas) {
		slog.Error(fmt.Sprintf("Índice fuera de rango al eliminar entrada: %d (len=%d)", indiceEliminado, len(c.Entradas)))
		return 0
	}

	c.Entradas = slices.Delete(c.Entradas, int(indiceEliminado), int(indiceEliminado)+1)

	slog.Debug(fmt.Sprintf("PID: %v - Cache Reemplazo - Entrada %v eliminada con el algoritmo %v", c.PID, entradaEliminada.Pagina, variables.CPUConfig.CacheReplacement))

	return indiceEliminado
}

func (c *Cache) LimpiarCache() {
	if !c.EstaHabilitada() {
		return // Cache deshabilitada
	}

	c.Mutex.Lock()
	entradas := c.Entradas
	c.Mutex.Unlock()

	for _, entrada := range entradas {
		if entrada.M {
			err := c.EnviarActualizacionDePagina(entrada.Pagina, entrada.Contenido)
			if err != nil {
				c.Mutex.Lock()
				slog.Error(fmt.Sprintf("Error al enviar actualización de página (PID: %v, Pagina: %v): %v", c.PID, entrada.Pagina, err))
				c.Mutex.Unlock()
				return
			}
		}
	}
	c.Mutex.Lock()
	c.Entradas = make([]EntradaCache, 0, c.Capacidad)
	c.Puntero = 0
	c.Mutex.Unlock()
}

func (c *Cache) EnviarActualizacionDePagina(pagina uint, contenido []byte) error {
	direccionLogica := pagina * uint(variables.PageSize)
	c.Mutex.Lock()
	pid := c.PID
	c.Mutex.Unlock()
	direccionFisica, err := mmu.TraducirDireccion(pid, direccionLogica)
	if err != nil {
		slog.Error(fmt.Sprintf("error al traducir la direccion lógica"))
	}

	url := fmt.Sprintf("http://%v:%v/escrituraCompleta?PID=%v&direccionFisica=%v",
		variables.CPUConfig.IpMemory,
		variables.CPUConfig.PortMemory,
		pid,
		direccionFisica)

	req, err := http.NewRequest("POST", url, bytes.NewReader(contenido))
	if err != nil {
		return fmt.Errorf("PID %d - error al crear la solicitud HTTP: %v", pid, err)
	}
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := variables.CPUClient.Do(req)
	if err != nil {
		return fmt.Errorf("PID %d - error al enviar la petición a Memoria: %v", pid, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("PID %d - error al leer respuesta de Memoria: %v", pid, err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("PID %d - Memoria devolvió %d: %s", pid, resp.StatusCode, string(body))
	}

	frame := direccionFisica / uint(variables.PageSize)

	slog.Info(fmt.Sprintf("PID: %v - Memory Update - Página: %v - Frame: %v", pid, pagina, frame))

	return nil
}
