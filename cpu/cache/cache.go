package cache

import (
	"fmt"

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
}

type RespuestaCache bool

const (
	CacheHit  RespuestaCache = true
	CacheMiss RespuestaCache = false
)

func (c *Cache) EstaHabilitada() bool {
	return c.Capacidad > 0
}

// ============ LEER ENTRADA ============ //

func (c *Cache) LeerEntrada(pagina uint) ([]byte, RespuestaCache) {
	if !c.EstaHabilitada() {
		return nil, CacheMiss // Cache está deshabilitada
	}

	for _, entrada := range c.Entradas {
		if entrada.Pagina == pagina {
			return entrada.Contenido, CacheHit // Entrada encontrada
		}
	}

	return nil, CacheMiss // Entrada no encontrada
}

// ============ ACTUALIZAR ENTRADA ============ //

func (c *Cache) ActualizarEntradaCompleta(pagina uint, pid uint, direccionFisica uint) error {
	if !c.EstaHabilitada() {
		return fmt.Errorf("La caché está deshabilitada") // Cache está deshabilitada, no se actualiza la entrada
	}

	return fmt.Errorf("La entrada no está presente en memoria")

	// Si la entrada no existe, se agrega una nueva
	//c.agregarEntrada(pagina, contenido)
}

// http://127.0.0.1:8002/lecturaCompleta?PID=0&direccionFisica=256

func SolicitarContenidoDePagina(pid uint, direccionFisica uint) {
	url := fmt.Sprintf("http://%v:%v/lecturaCompleta?PID=%v&direccionFisica=%v", variables.CPUConfig.IpMemory, variables.CPUConfig.PortMemory, pid, direccionFisica)

}

func (c *Cache) ActualizarEntradaParcialmente(pagina uint, desplazamiento uint, contenido []byte) error {
	if !c.EstaHabilitada() {
		return fmt.Errorf("La caché está deshabilitada")
	}

	for i, entrada := range c.Entradas {
		if entrada.Pagina == pagina {

			if desplazamiento+uint(len(contenido)) > uint(len(entrada.Contenido)) {
				return fmt.Errorf("el contenido excede el tamaño de la entrada")
			}

			copy(c.Entradas[i].Contenido[desplazamiento:], contenido)
			return nil
		}
	}

	return fmt.Errorf("La entrada no está presente en caché")
}

func (c *Cache) agregarEntrada(pagina uint, contenido []byte) {
	if len(c.Entradas) >= c.Capacidad {
		c.eliminarEntrada()
	}

	c.Entradas = append(c.Entradas, EntradaCache{
		Pagina:    pagina,
		Contenido: contenido,
	})
}

func (c *Cache) eliminarEntrada() {
	// Implementar el algoritmo de reemplazo
	if c.Reemplazo == "CLOCK" {
		c.Clock()
	} else if c.Reemplazo == "CLOCK-M" {
		c.ClockM()
	}
}

// ============ LIMPIAR CACHE ============ //

func (c *Cache) LimpiarCache() {
	if !c.EstaHabilitada() {
		return // Cache está deshabilitada
	}

	// TODO: Actualizar modificaciones en memoria

	c.Entradas = make([]EntradaCache, 0, c.Capacidad) // Reinicia las entradas de la cache
}
