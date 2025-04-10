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
}

func PlanificarArchivoDeProcesos(archivoPseudocodigo string, tamanioProceso int, schedulerAlgorithm string) {
	fmt.Printf("Planificando el archivo de procesos: %s con tamaño %d usando el algoritmo %s\n", archivoPseudocodigo, tamanioProceso, schedulerAlgorithm)
	// TODO
}
