package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/cpu/cicloInstruccion"
	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	funciones.VerificarEIniciar()
	variables.IdCpu = os.Args[1]

	logs.ConfigurarLogger(fmt.Sprintf("%s.log", variables.IdCpu), variables.CPUConfig.LogLevel)

	globals.IniciarConfig(fmt.Sprintf("config/%s.json", variables.IdCpu), &variables.CPUConfig)

	funciones.InitTLB()

	funciones.InitCache()

	var err error
	variables.PageSize, err = funciones.SolicitarPageSize()

	if err != nil {
		return
	}
	mux := http.NewServeMux()

	funciones.ConectarKernel(variables.IdCpu)

	mux.HandleFunc("POST /procesos", cicloInstruccion.RecibirInstruccionDeKernel)
	mux.HandleFunc("POST /interrupcion", funciones.RecibirInterrupcion)

	err = globals.IniciarServidor(variables.CPUConfig.PortCPU, mux)
	if err != nil {
		log.Fatalf("Error al iniciar servidor para peticiones: %v", err)
		return
	}
}
