package cache

// Clock Implementación del algoritmo CLOCK
func (c *Cache) Clock() (*EntradaCache, uint) {
	c.Mutex.Lock()
	cantidadEntradas := len(c.Entradas)
	c.Mutex.Unlock()
	for {
		c.Mutex.Lock()
		entrada := &c.Entradas[c.Puntero]
		c.Mutex.Unlock()

		if !entrada.R {
			c.Mutex.Lock()
			entradaEliminada := c.Entradas[c.Puntero]

			indice := c.Puntero
			c.Puntero = (c.Puntero + 1) % cantidadEntradas
			c.Mutex.Unlock()
			return &entradaEliminada, uint(indice)
		}
		entrada.R = false
		c.Mutex.Lock()
		c.Puntero = (c.Puntero + 1) % cantidadEntradas
		c.Mutex.Unlock()
	}
}

func (c *Cache) ClockM() (*EntradaCache, uint) {
	c.Mutex.Lock()
	cantidadEntradas := len(c.Entradas)
	c.Mutex.Unlock()

	for {
		for i := 0; i < cantidadEntradas; i++ {
			c.Mutex.Lock()
			ptr := c.Puntero
			c.Mutex.Unlock()

			indice := (ptr + i) % cantidadEntradas
			c.Mutex.Lock()
			entrada := &c.Entradas[indice]
			c.Mutex.Unlock()

			if !entrada.R && !entrada.M {
				c.Mutex.Lock()
				entradaEliminada := c.Entradas[indice]
				lenEntrada := len(c.Entradas)
				c.Mutex.Unlock()
				if lenEntrada > 0 {
					c.Mutex.Lock()
					c.Puntero = (indice + 1) % cantidadEntradas
					c.Mutex.Unlock()
				} else {
					c.Mutex.Lock()
					c.Puntero = 0
					c.Mutex.Unlock()
				}
				return &entradaEliminada, uint(indice)
			}
		}

		for i := 0; i < cantidadEntradas; i++ {
			c.Mutex.Lock()
			ptr := c.Puntero
			c.Mutex.Unlock()
			indice := (ptr + i) % cantidadEntradas

			c.Mutex.Lock()
			entrada := &c.Entradas[indice]
			c.Mutex.Unlock()

			if !entrada.R && entrada.M {
				c.Mutex.Lock()
				entradaEliminada := c.Entradas[indice]
				c.Mutex.Unlock()
				if cantidadEntradas > 0 {
					c.Mutex.Lock()
					c.Puntero = (indice + 1) % cantidadEntradas
					c.Mutex.Unlock()
				} else {
					c.Mutex.Lock()
					c.Puntero = 0
					c.Mutex.Unlock()
				}
				return &entradaEliminada, uint(indice)
			}
		}

		for i := 0; i < cantidadEntradas; i++ {
			c.Mutex.Lock()
			indice := (c.Puntero + i) % cantidadEntradas
			c.Entradas[indice].R = false
			c.Mutex.Unlock()
		}
	}
}
