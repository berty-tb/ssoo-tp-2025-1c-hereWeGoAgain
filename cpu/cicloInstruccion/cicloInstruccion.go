package cicloInstruccion

import (
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cache"
	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/interrupcion"
	"github.com/sisoputnfrba/tp-golang/cpu/tlb"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
	"time"
)

func RecibirInstruccionDeKernel(w http.ResponseWriter, r *http.Request) {
	var datos globals.InterfazProceso
	err := json.NewDecoder(r.Body).Decode(&datos)
	if err != nil {
		http.Error(w, "Error decodificando JSON", http.StatusBadRequest)
		return
	}

	cache.CacheCPU.PID = datos.PID
	//variables.ContadorDeRafaga = 0
	variables.InicioRafaga = time.Now() //opcion 1
	tlb.TLBCpu.LimpiarTLB()
	cache.CacheCPU.LimpiarCache()

	fmt.Printf("Recibido PID: %d, PC: %d\n", datos.PID, datos.PC)

	interrupcion.Set(false)

	err = CicloDeInstruccion(datos)

	log.Printf("Cache limpiada: %v", cache.CacheCPU)

	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "Error enviando respuesta a Kernel")
		return
	}

	jsonR.RespondWithJSON(w, http.StatusOK, "Procesos recibido")
}

func CicloDeInstruccion(interfaz globals.InterfazProceso) error {
	for !interrupcion.Get() {
		//variables.InicioRafaga = time.Now() //opcion 2
		fmt.Printf("\n---------------------------------------\n")

		instruccion, err := Fetch(interfaz)
		if err != nil {
			return fmt.Errorf("error al solicitar instrucción a memoria: %v", http.StatusInternalServerError)
		}

		instruccionDecodificada, err := Decode(instruccion)
		if err != nil {
			return fmt.Errorf("error al decodificar la instrucción: %v", http.StatusInternalServerError)
		}

		log.Printf("Instruccion: %v", instruccionDecodificada.Codigo)

		err = Execute(instruccionDecodificada, &interfaz)
		if err != nil {
			return fmt.Errorf("error al ejecutar la instrucción: %v", http.StatusInternalServerError)
		}

		var motivo string
		switch instruccionDecodificada.Codigo {
		case "EXIT":
			motivo = "EXIT"
		case "IO":
			motivo = "BLOCKED"
		default:
			motivo = "PROXIMA_INSTRUCCION"
		}

		variables.RafagaReal = time.Since(variables.InicioRafaga).Milliseconds()

		respuesta := globals.RespuestaCPU{
			PID:        interfaz.PID,
			PC:         interfaz.PC,
			Motivo:     motivo,
			CpuId:      variables.IdCpu,
			RafagaReal: variables.RafagaReal,
		}

		err = funciones.EnviarRespuestaAKernel(respuesta)
		if err != nil {
			return fmt.Errorf("error al enviar la respuesta a Kernel: %v", http.StatusInternalServerError)
		}

		if motivo == "BLOCKED" || motivo == "EXIT" {
			break
		}

		err = CheckInterrupt(interfaz)
		if err != nil {
			return fmt.Errorf("error al hacer el check interrupt: %v", http.StatusInternalServerError)
		}
		fmt.Printf("Ciclo de instrucción cumplido\n")
		fmt.Printf("FINAL DEL CICLO: PC = %d\n", interfaz.PC)
	}

	return nil
}
