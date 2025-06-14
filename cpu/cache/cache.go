package cache

type EntradaCache struct {
	Pagina uint
	Frame  uint
	// Variables adicionales para los algoritmos de reemplazo
}

type Cache struct {
	Entradas  []EntradaCache
	Capacidad int
	Reemplazo string // CLOCK o CLOCK-M
}

type RespuestaCache bool

const (
	TLBHit  RespuestaCache = true
	TLBMiss RespuestaCache = false
)

func (c *Cache) EstaHabilitada() bool {
	return c.Capacidad > 0
}
