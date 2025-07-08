package cache

import (
	"slices"
)

// Clock Implementación del algoritmo CLOCK
func (c *Cache) Clock() (*EntradaCache, uint) {
	cantidadEntradas := len(c.Entradas)
	for {
		entrada := &c.Entradas[c.Puntero]

		if !entrada.R {
			// Si el bit de referencia es 0, se elimina la entrada
			entradaEliminada := c.Entradas[c.Puntero]
			//c.Entradas = slices.Delete(c.Entradas, c.Puntero, c.Puntero+1)

			indice := c.Puntero
			// Avanza el puntero
			c.Puntero = (c.Puntero + 1) % cantidadEntradas
			return &entradaEliminada, uint(indice)
		}
		entrada.R = false
		c.Puntero = (c.Puntero + 1) % cantidadEntradas
	}
}

// ClockM Implementación del algoritmo CLOCK-M (Mejorado)
func (c *Cache) ClockM() (*EntradaCache, uint) {
	// Cantidad inicial de entradas
	cantidadEntradas := len(c.Entradas)

	// Bucle infinito estilo “reloj”
	for {
		// Primera pasada: buscar (R=0, M=0)
		for i := 0; i < cantidadEntradas; i++ {
			indice := (c.Puntero + i) % cantidadEntradas
			entrada := &c.Entradas[indice]

			if !entrada.R && !entrada.M {
				// Copiamos la entrada antes de eliminarla
				entradaEliminada := c.Entradas[indice]
				// Eliminamos del slice
				//c.Entradas = slices.Delete(c.Entradas, indice, indice+1)
				// Ajustamos el puntero al siguiente slot válido
				if len(c.Entradas) > 0 {
					c.Puntero = (indice + 1) % cantidadEntradas
				} else {
					c.Puntero = 0
				}
				return &entradaEliminada, uint(indice)
			}
		}

		// Segunda pasada: buscar (R=0, M=1)
		for i := 0; i < cantidadEntradas; i++ {
			indice := (c.Puntero + i) % cantidadEntradas
			entrada := &c.Entradas[indice]

			if !entrada.R && entrada.M {
				entradaEliminada := c.Entradas[indice]
				c.Entradas = slices.Delete(c.Entradas, indice, indice+1)
				if len(c.Entradas) > 0 {
					c.Puntero = (indice + 1) % cantidadEntradas
				} else {
					c.Puntero = 0
				}
				return &entradaEliminada, uint(indice)
			}
		}

		// Reset de bits R (segunda oportunidad)
		for i := 0; i < cantidadEntradas; i++ {
			indice := (c.Puntero + i) % cantidadEntradas
			c.Entradas[indice].R = false
		}
	}
}
