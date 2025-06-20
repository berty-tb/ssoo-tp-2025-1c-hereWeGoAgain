package cache

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
)

type EntradaCache struct {
	Pagina    uint
	Contenido []byte
	R         bool // Bit de referencia
	M         bool // Bit modificado, para CLOCK-M
}

type Cache struct {
	Entradas  []EntradaCache
	Capacidad int
	Reemplazo string // CLOCK o CLOCK-M
	Puntero   int    // Puntero para los algoritmos
	PID       uint
}

type RespuestaCache bool

const (
	CacheHit  RespuestaCache = true
	CacheMiss RespuestaCache = false
)

var CacheCPU Cache

func (c *Cache) EstaHabilitada() bool {
	return c.Capacidad > 0
}

// ============ LEER ENTRADA ============ //

func (c *Cache) LeerEntrada(pagina uint) ([]byte, RespuestaCache) {
	if !c.EstaHabilitada() {
		log.Printf("La cache está deshabilitada")
		return nil, CacheMiss // Cache está deshabilitada
	}

	for i, entrada := range c.Entradas {
		if entrada.Pagina == pagina {
			c.Entradas[i].R = true
			log.Printf("“PID: %v - Cache Hit - Pagina: %v”", c.PID, pagina)
			return entrada.Contenido, CacheHit // Entrada encontrada
		}
	}

	log.Printf("PID: %v - Cache Miss - Pagina: %v", c.PID, pagina)
	return nil, CacheMiss // Entrada no encontrada
}

// ============ ACTUALIZAR ENTRADA ============ //

func (c *Cache) ActualizarEntradaParcialmente(pagina uint, desplazamiento uint, contenido []byte) error {
	if !c.EstaHabilitada() {
		return fmt.Errorf("La caché está deshabilitada")
	}

	for i, entrada := range c.Entradas {
		if entrada.Pagina == pagina {

			if desplazamiento+uint(len(contenido)) > uint(len(entrada.Contenido)) {
				return fmt.Errorf("el contenido excede el tamaño de la entrada")
			}

			c.Entradas[i].R = true
			c.Entradas[i].M = true

			copy(c.Entradas[i].Contenido[desplazamiento:], contenido)

			log.Printf("“PID: %v - Cache Hit - Pagina: %v”", c.PID, pagina)
			return nil
		}
	}

	log.Printf("PID: %v - Cache Miss - Pagina: %v", c.PID, pagina)
	return fmt.Errorf("La entrada no está presente en caché")
}

func (c *Cache) ActualizarEntradaCompleta(pagina uint, direccionFisica uint) error {
	if !c.EstaHabilitada() {
		return fmt.Errorf("La caché está deshabilitada") // Cache está deshabilitada, no se actualiza la entrada
	}

	contenido, err := SolicitarContenidoDePagina(c.PID, direccionFisica)
	if err != nil {
		return fmt.Errorf("Error al solicitar contenido de página: %s", err.Error())
	}

	c.agregarEntrada(pagina, contenido)

	log.Printf("PID: %v - Cache Add - Pagina: %v", c.PID, pagina)

	return nil
}

func SolicitarContenidoDePagina(pid uint, direccionFisica uint) ([]byte, error) {
	url := fmt.Sprintf("http://%v:%v/lecturaCompleta?PID=%v&direccionFisica=%v", variables.CPUConfig.IpMemory, variables.CPUConfig.PortMemory, pid, direccionFisica)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("Error al crear la request de solicitud de contenido de página a memoria: %s", err.Error())
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := variables.CPUClient.Do(req)
	if err != nil {
		fmt.Printf("Error al hacer la request a Memoria: %s", err.Error())
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Respuesta inválida de Memoria: %v", resp.StatusCode)
		return nil, fmt.Errorf("respuesta inválida de Memoria: %v", resp.StatusCode)
	}

	var resultado struct {
		Pagina string `json:"pagina"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&resultado); err != nil {
		fmt.Printf("Error al parsear JSON: %s", err.Error())
		return nil, err
	}

	// Convertir el string de la página a bytes
	paginaBytes := []byte(resultado.Pagina)

	return paginaBytes, nil

}

func (c *Cache) agregarEntrada(pagina uint, contenido []byte) {
	if len(c.Entradas) >= c.Capacidad {
		indice := c.eliminarEntrada()
		// Agregar de acuerdo a la posicion que devolvio el algoritmo
		c.Entradas[indice] = EntradaCache{
			Pagina:    pagina,
			Contenido: contenido,
			R:         true,
			M:         false,
		}
	}

	// Agregar en la ultima que se pueda con append
	c.Entradas = append(c.Entradas, EntradaCache{
		Pagina:    pagina,
		Contenido: contenido,
		R:         true,
		M:         false,
	})
}

func (c *Cache) eliminarEntrada() uint {
	// Implementa el algoritmo de reemplazo
	var entradaEliminada *EntradaCache
	var indiceEliminado uint
	if c.Reemplazo == "CLOCK" {
		entradaEliminada, indiceEliminado = c.Clock()
	} else if c.Reemplazo == "CLOCK-M" {
		entradaEliminada, indiceEliminado = c.ClockM()
	}

	// Si la página fue modificada, se le envian los cambios a la memoria
	if entradaEliminada.M {
		c.EnviarActualizacionDePagina(entradaEliminada.Pagina, entradaEliminada.Contenido)
	}

	return indiceEliminado
}

// ============ LIMPIAR CACHE ============ //

func (c *Cache) LimpiarCache() {
	if !c.EstaHabilitada() {
		return // Cache está deshabilitada
	}

	for _, entrada := range c.Entradas {

		if entrada.M {
			c.EnviarActualizacionDePagina(entrada.Pagina, entrada.Contenido)
		}

		c.Entradas = make([]EntradaCache, 0, c.Capacidad) // Reinienicia las entradas de la cache
	}
}

// ============ ENVÍO DE ACTUALIZACIONES A MEMORIA ============ //

func (c *Cache) EnviarActualizacionDePagina(pagina uint, contenido []byte) error {
	// 1. Traducción de dirección
	direccionFisica := pagina * uint(variables.PageSize)

	// 2. Preparar la URL con parámetro de query
	url := fmt.Sprintf("http://%v:%v/escrituraCompleta?direccionFisica=%v",
		variables.CPUConfig.IpMemory,
		variables.CPUConfig.PortMemory,
		direccionFisica)

	// 3. Crear la solicitud HTTP con el contenido como cuerpo binario
	resp, err := http.Post(url, "application/octet-stream", bytes.NewReader(contenido))
	if err != nil {
		return fmt.Errorf("error al enviar la petición: %v", err)
	}
	defer resp.Body.Close()

	// 4. Verificar respuesta
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("error en la respuesta del servidor (código %d): %s",
			resp.StatusCode, string(body))
	}

	log.Printf("PID: %v - Memory Update - Pagina: %v", c.PID, pagina)

	return nil
}
