package cache

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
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
}

type RespuestaCache bool

const (
	CacheHit  RespuestaCache = true
	CacheMiss RespuestaCache = false
)

var ErrCacheDeshabilitada = errors.New("la caché está deshabilitada")
var ErrEntradaAusenteEnCache = errors.New("la entrada no está presente en caché")

func (c *Cache) EstaHabilitada() bool {
	return c.Capacidad > 0
}

// ============ LOGGING DEL ESTADO DE LA CACHE ============ //
func (c *Cache) logCache() {
	var contenido []string
	for i := 0; i < c.Capacidad; i++ {
		if i < len(c.Entradas) {
			contenido = append(contenido, fmt.Sprintf("Pag %d", c.Entradas[i].Pagina))
		} else {
			contenido = append(contenido, "-")
		}
	}
	log.Printf("Cache Actualizada: [ %s ]", strings.Join(contenido, " , "))
}

// ============ LEER ENTRADA ============ //
func (c *Cache) LeerEntrada(pagina uint, desplazamiento uint, tamanio uint) ([]byte, error) {
	if !c.EstaHabilitada() {
		log.Printf("PID %v - La cache está deshabilitada", c.PID)
		return nil, ErrCacheDeshabilitada
	}

	for i, entrada := range c.Entradas {
		if entrada.Pagina == pagina {
			c.Entradas[i].R = true

			log.Printf("PID: %v - Cache Hit - Pagina: %v", c.PID, pagina)

			if desplazamiento+tamanio > uint(len(entrada.Contenido)) {
				log.Printf("PID: %v - Lectura fallida por exceso de fin de página", c.PID)
				return nil, ErrEntradaAusenteEnCache
			}

			lectura := make([]byte, tamanio)
			copy(lectura, entrada.Contenido[desplazamiento:desplazamiento+tamanio])

			return lectura, nil
		}
	}

	log.Printf("PID: %v - Cache Miss - Pagina: %v", c.PID, pagina)
	return nil, ErrEntradaAusenteEnCache
}

// ============ ACTUALIZAR ENTRADA ============ //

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

			copy(c.Entradas[i].Contenido[desplazamiento:], contenido)

			log.Printf("PID: %v - Cache Hit - Pagina: %v", c.PID, pagina)
			return nil
		}
	}

	log.Printf("PID: %v - Cache Miss - Pagina: %v", c.PID, pagina)
	return ErrEntradaAusenteEnCache
}

func (c *Cache) ActualizarEntradaCompleta(pagina uint, direccionFisica uint) error {
	if !c.EstaHabilitada() {
		return nil
	}

	log.Printf("PID: %v - Cache - Solicitando contenido de página %v", c.PID, pagina)

	contenido, err := SolicitarContenidoDePagina(c.PID, direccionFisica)

	if err != nil {
		return fmt.Errorf("error al solicitar contenido de página: %s", err.Error())
	}

	log.Printf("PID: %v - Cache - Contenido recibido para página %v", c.PID, pagina)

	c.agregarEntrada(pagina, contenido)

	log.Printf("PID: %v - Cache Add - Página: %v", c.PID, pagina)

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

	if len(body) != int(variables.PageSize) {
		log.Printf("PID: %d - Advertencia: se esperaba una página de %d bytes, pero se recibieron %d bytes", pid, variables.PageSize, len(body))
		return nil, fmt.Errorf("tamaño incorrecto de página recibida")
	}

	return body, nil
}

func (c *Cache) agregarEntrada(pagina uint, contenido []byte) {
	if len(c.Entradas) >= c.Capacidad {
		indice := c.eliminarEntrada()
		c.Entradas = slices.Insert(c.Entradas, int(indice), EntradaCache{
			Pagina:    pagina,
			Contenido: contenido,
			R:         true,
			M:         false,
		})
	} else {
		c.Entradas = append(c.Entradas, EntradaCache{
			Pagina:    pagina,
			Contenido: contenido,
			R:         true,
			M:         false,
		})
	}

	c.logCache() // Mostrar el estado de la caché
}

func (c *Cache) eliminarEntrada() uint {
	var entradaEliminada *EntradaCache
	var indiceEliminado uint

	if c.Reemplazo == "CLOCK" {
		entradaEliminada, indiceEliminado = c.Clock()
	} else if c.Reemplazo == "CLOCK-M" {
		entradaEliminada, indiceEliminado = c.ClockM()
	}

	if entradaEliminada == nil {
		log.Printf("No se pudo encontrar una entrada a eliminar")
		return 0
	}

	log.Printf("PID: %v - Cache Reemplazo - Entrada %v eliminada con el algoritmo %v", c.PID, entradaEliminada.Pagina, variables.CPUConfig.CacheReplacement)

	if entradaEliminada.M {
		err := c.EnviarActualizacionDePagina(entradaEliminada.Pagina, entradaEliminada.Contenido)
		if err != nil {
			log.Printf("Error al enviar página modificada a Memoria (PID: %v, Pagina: %v): %v", c.PID, entradaEliminada.Pagina, err)
		}
	}

	c.Entradas = slices.Delete(c.Entradas, int(indiceEliminado), int(indiceEliminado)+1)

	return indiceEliminado
}

// ============ LIMPIAR CACHE ============ //

func (c *Cache) LimpiarCache() {
	if !c.EstaHabilitada() {
		return // Cache deshabilitada
	}

	for _, entrada := range c.Entradas {
		if entrada.M {
			err := c.EnviarActualizacionDePagina(entrada.Pagina, entrada.Contenido)
			if err != nil {
				log.Printf("Error al enviar actualización de página (PID: %v, Pagina: %v): %v", c.PID, entrada.Pagina, err)
				return
			}
		}
	}
	c.Entradas = make([]EntradaCache, 0, c.Capacidad)
	c.Puntero = 0
}

// ============ ENVÍO DE ACTUALIZACIONES A MEMORIA ============ //

func (c *Cache) EnviarActualizacionDePagina(pagina uint, contenido []byte) error {
	direccionFisica := pagina * variables.PageSize

	log.Printf("LEN DE CONTENIDO: %v", len(contenido))

	url := fmt.Sprintf("http://%v:%v/escrituraCompleta?PID=%v&direccionFisica=%v",
		variables.CPUConfig.IpMemory,
		variables.CPUConfig.PortMemory,
		c.PID,
		direccionFisica)

	req, err := http.NewRequest("POST", url, bytes.NewReader(contenido))
	if err != nil {
		return fmt.Errorf("PID %d - error al crear la solicitud HTTP: %v", c.PID, err)
	}
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := variables.CPUClient.Do(req)
	if err != nil {
		return fmt.Errorf("PID %d - error al enviar la petición a Memoria: %v", c.PID, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("PID %d - error al leer respuesta de Memoria: %v", c.PID, err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("PID %d - Memoria devolvió %d: %s", c.PID, resp.StatusCode, string(body))
	}

	log.Printf("PID: %v - Cache Writeback - Página: %v - Dirección física: %v", c.PID, pagina, direccionFisica)

	return nil
}
