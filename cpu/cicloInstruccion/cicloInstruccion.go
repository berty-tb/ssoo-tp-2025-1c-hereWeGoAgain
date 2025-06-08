package cicloInstruccion

import (
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/funciones"

	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func RecibirInstruccionDeKernel(w http.ResponseWriter, r *http.Request) {
	var datos globals.InterfazProceso
	err := json.NewDecoder(r.Body).Decode(&datos)
	if err != nil {
		http.Error(w, "Error decodificando JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf("Recibido PID: %d, PC: %d\n", datos.PID, datos.PC)

	variables.Interrupcion = false

	err = CicloDeInstruccion(datos)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "Error enviando respuesta a Kernel")
		return
	}

	jsonR.RespondWithJSON(w, http.StatusOK, "Procesos recibido")
}

func CicloDeInstruccion(interfaz globals.InterfazProceso) error {
	for !variables.Interrupcion {
		time.Sleep(3000 * time.Millisecond)
		fmt.Printf("\n---------------------------------------\n")
		fmt.Printf("ANTES DEL CICLO: PC=%d\n", interfaz.PC)

		instruccion, err := Fetch(interfaz)
		if err != nil {
			return fmt.Errorf("error al solicitar instrucción a memoria: %v", http.StatusInternalServerError)
		}

		instruccionDecodificada, err := Decode(instruccion)
		if err != nil {
			return fmt.Errorf("error al decodificar la instrucción: %v", http.StatusInternalServerError)
		}

		var motivo string
		log.Printf("Instrucciocion: %v", instruccionDecodificada.Codigo)
		if instruccionDecodificada.Codigo == "EXIT" {
			motivo = "EXIT"
		} else {
			motivo = "PROXIMA_INSTRUCCION"
		}

		err = Execute(instruccionDecodificada, &interfaz)
		if err != nil {
			return fmt.Errorf("error al ejecutar la instrucción: %v", http.StatusInternalServerError)
		}

		respuesta := globals.RespuestaCPU{
			PID:    interfaz.PID,
			PC:     interfaz.PC,
			Motivo: motivo,
			CpuId:  variables.IdCpu,
		}

		err = funciones.EnviarRespuestaAKernel(respuesta)

		err = CheckInterrupt(interfaz)
		if err != nil {
			return fmt.Errorf("error al hacer el check interrupt: %v", http.StatusInternalServerError)
		}
		fmt.Printf("Ciclo de instrucción cumplido\n")
		fmt.Printf("FINAL DEL CICLO: PC = %d\n", interfaz.PC)
	}
	return nil
}
