package cicloInstruccion

import (
	"encoding/json"
	"fmt"

	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/cpu/cache"
	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/interrupcion"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

func RecibirInstruccionDeKernel(w http.ResponseWriter, r *http.Request) {
	var datos globals.InterfazProceso
	err := json.NewDecoder(r.Body).Decode(&datos)
	if err != nil {
		http.Error(w, "Error decodificando JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf("Recibido PID: %d, PC: %d\n", datos.PID, datos.PC)

	interrupcion.Set(false)

	err = CicloDeInstruccion(datos)

	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, "Error enviando respuesta a Kernel")
		return
	}

	jsonR.RespondWithJSON(w, http.StatusOK, "Procesos recibido")
}

func CicloDeInstruccion(interfaz globals.InterfazProceso) error {
	for !interrupcion.Get() {
		time.Sleep(500 * time.Millisecond)
		fmt.Printf("\n---------------------------------------\n")
		fmt.Printf("ANTES DEL CICLO: PC=%d\n", interfaz.PC)

		log.Printf("ARRANCO A HACER FETCH")
		instruccion, err := Fetch(interfaz)
		if err != nil {
			return fmt.Errorf("error al solicitar instrucción a memoria: %v", http.StatusInternalServerError)
		}

		log.Printf("ARRANCO A HACER DECODE")
		instruccionDecodificada, err := Decode(instruccion)
		if err != nil {
			return fmt.Errorf("error al decodificar la instrucción: %v", http.StatusInternalServerError)
		}

		log.Printf("Instruccion: %v", instruccionDecodificada.Codigo)

		log.Printf("ARRANCO A HACER EXECUTE")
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

		respuesta := globals.RespuestaCPU{
			PID:    interfaz.PID,
			PC:     interfaz.PC,
			Motivo: motivo,
			CpuId:  variables.IdCpu,
		}
		log.Printf("ARRANCO A MANDAR RESPUESTA A KERNEL")
		err = funciones.EnviarRespuestaAKernel(respuesta)
		if err != nil {
			return fmt.Errorf("error al enviar la respuesta a Kernel: %v", http.StatusInternalServerError)
		}

		if motivo == "BLOCKED" || motivo == "EXIT" {
			break
		}

		log.Printf("VERIFICO INTERRUPCION")
		err = CheckInterrupt(interfaz)
		if err != nil {
			return fmt.Errorf("error al hacer el check interrupt: %v", http.StatusInternalServerError)
		}
		fmt.Printf("Ciclo de instrucción cumplido\n")
		fmt.Printf("FINAL DEL CICLO: PC = %d\n", interfaz.PC)
	}

	cacheClean := cache.ObtenerCacheParaPID(interfaz.PID)

	variables.TLB.LimpiarTLB()
	cacheClean.LimpiarCache()
	return nil
}
