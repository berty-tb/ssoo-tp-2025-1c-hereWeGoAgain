package cache

// Clock Implementación del algoritmo CLOCK
func (c *Cache) Clock() (*EntradaCache, uint) {
	cantidadEntradas := len(c.Entradas)
	for {
		entrada := &c.Entradas[c.Puntero]

		if !entrada.R {
			entradaEliminada := c.Entradas[c.Puntero]

			indice := c.Puntero
			c.Puntero = (c.Puntero + 1) % cantidadEntradas
			return &entradaEliminada, uint(indice)
		}
		entrada.R = false
		c.Puntero = (c.Puntero + 1) % cantidadEntradas
	}
}

func (c *Cache) ClockM() (*EntradaCache, uint) {
	cantidadEntradas := len(c.Entradas)

	for {
		for i := 0; i < cantidadEntradas; i++ {
			indice := (c.Puntero + i) % cantidadEntradas
			entrada := &c.Entradas[indice]

			if !entrada.R && !entrada.M {
				entradaEliminada := c.Entradas[indice]
				if len(c.Entradas) > 0 {
					c.Puntero = (indice + 1) % cantidadEntradas
				} else {
					c.Puntero = 0
				}
				return &entradaEliminada, uint(indice)
			}
		}

		for i := 0; i < cantidadEntradas; i++ {
			indice := (c.Puntero + i) % cantidadEntradas
			entrada := &c.Entradas[indice]

			if !entrada.R && entrada.M {
				entradaEliminada := c.Entradas[indice]
				if len(c.Entradas) > 0 {
					c.Puntero = (indice + 1) % cantidadEntradas
				} else {
					c.Puntero = 0
				}
				return &entradaEliminada, uint(indice)
			}
		}

		for i := 0; i < cantidadEntradas; i++ {
			indice := (c.Puntero + i) % cantidadEntradas
			c.Entradas[indice].R = false
		}
	}
}
