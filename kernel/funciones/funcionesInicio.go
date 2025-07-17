package funciones

import (
	"bufio"
	"fmt"
	"log"
	"os"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
)

func VerificarEIniciar() {
	if len(os.Args) < 2 {
		fmt.Println("Debe pasar 2 argumentos para el inicio de este módulo. Uso: ./programa <argumento1> <argumento2>")
		log.Fatal("Faltan argumentos")
	}
}

func EsperarEnterParaIniciar() {
	fmt.Println("🔁 Kernel iniciado. Esperando ENTER para iniciar planificación de largo plazo...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
	close(variables.LargoPlazoIniciado)
	fmt.Println("✅ Planificación de largo plazo iniciada.")
}
