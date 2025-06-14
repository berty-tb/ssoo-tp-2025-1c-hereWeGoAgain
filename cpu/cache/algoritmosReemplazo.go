package cache

import "slices"

// Implementación del algoritmo CLOCK
func (c *Cache) Clock() {
	n := len(c.Entradas)
	for {
		e := &c.Entradas[c.Puntero]

		if !e.R {
			// Si el bit de referencia es 0, se elimina la entrada
			c.Entradas = slices.Delete(c.Entradas, c.Puntero, c.Puntero+1)

			// Si se eliminó la última entrada, reinicia el puntero
			if c.Puntero >= len(c.Entradas) {
				c.Puntero = 0
			}
			return
		} else {
			// Da segunda oportunidad
			e.R = false
			c.Puntero = (c.Puntero + 1) % n
		}
	}
}

// Implementación del algoritmo CLOCK-M
func (c *Cache) ClockM() {

	// Aquí se implementaría la lógica del algoritmo CLOCK-M
	// Por ejemplo, recorrer las entradas y eliminar la primera que no esté en uso,
	// teniendo en cuenta el bit modificado
}
