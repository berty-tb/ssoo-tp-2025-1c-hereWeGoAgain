package cache

type EntradaCache struct {
	Pagina    uint
	Contenido []byte
	// Variables adicionales para los algoritmos de reemplazo
}

type Cache struct {
	Entradas  []EntradaCache
	Capacidad int
	Reemplazo string // CLOCK o CLOCK-M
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

func (c *Cache) LeerEntrada(pagina uint, tamanio uint) ([]byte, RespuestaCache) {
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

func (c *Cache) ActualizarEntrada(pagina uint, contenido []byte) {
	if !c.EstaHabilitada() {
		return // Cache está deshabilitada, no se actualiza la entrada
	}

	for i, entrada := range c.Entradas {
		if entrada.Pagina == pagina {
			c.Entradas[i].Contenido = contenido // Actualiza el contenido de la entrada
			return
		}
	}

	// Si la entrada no existe, se agrega una nueva
	c.agregarEntrada(pagina, contenido)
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
		// TODO: Implementación del algoritmo CLOCK
	} else if c.Reemplazo == "CLOCK-M" {
		// TODO: Implementación del algoritmo CLOCK-M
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
