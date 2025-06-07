package cicloInstruccion

import (
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log"
	"net/http"
)

func RecibirInstruccionDeKernel(w http.ResponseWriter, r *http.Request) {
	var datos globals.InterfazProceso
	err := json.NewDecoder(r.Body).Decode(&datos)
	if err != nil {
		http.Error(w, "Error decodificando JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf("Recibido PID: %d, PC: %d\n", datos.PID, datos.PC)

	instruccion, err := Fetch(datos)
	if err != nil {
		http.Error(w, "Error al solicitar instrucción a memoria", http.StatusInternalServerError)
		return
	}

	instruccionDecodificada, interfazProceso, err := Decode(instruccion)
	if err != nil {
		http.Error(w, "Error al decodificar la instrucción", http.StatusInternalServerError)
		return
	}

	var motivo string
	log.Printf("Instrucciocion: %v", instruccionDecodificada.Codigo)
	if instruccionDecodificada.Codigo == "EXIT" {
		motivo = "EXIT"
	} else {
		motivo = "PROXIMA_INSTRUCCION"
	}

	err = Execute(instruccionDecodificada, interfazProceso)
	if err != nil {
		http.Error(w, "Error al ejecutar la instrucción", http.StatusBadRequest)
		return
	}

	respuesta := globals.RespuestaCPU{
		PID:    interfazProceso.PID,
		PC:     interfazProceso.PC,
		Motivo: motivo,
		CpuId:  variables.IdCpu,
	}

	err = funciones.EnviarRespuestaAKernel(respuesta)
	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "Error enviando respuesta a Kernel")
		return
	}

	jsonR.RespondWithJSON(w, http.StatusOK, "Procesos recibido")
}
