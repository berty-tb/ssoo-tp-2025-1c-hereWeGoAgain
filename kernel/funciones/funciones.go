package funciones

import (
	"fmt"
	"log"
	"os"
)

func VerificarEIniciar() {
	// Verificar si se pasaron argumentos
	if len(os.Args) < 2 {
		fmt.Println("Debe pasar 2 argumentos para el inicio de este módulo. Uso: ./programa <argumento1> <argumento2>")
		log.Fatal("Faltan argumentos")
	}
	// Verificar si el primer argumento es un archivo
	archivoPseudocodigo := os.Args[1]
	tamanioProceso := os.Args[2]
	fmt.Printf("El archivo de pseudocódigo es: %s\n", archivoPseudocodigo)
	fmt.Printf("El tamaño del proceso es: %s\n", tamanioProceso)

}
