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
	// EsperarInicio()
}

func EsperarInicio() {
	fmt.Println("Presione Enter para iniciar")
	fmt.Scanln()
	fmt.Println("Inicialización exitosa")
}
