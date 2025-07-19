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
	"log/slog"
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

	cache.CacheCPU.Mutex.Lock()
	cache.CacheCPU.PID = datos.PID
	cache.CacheCPU.Mutex.Unlock()

	tlb.TLBCpu.Mutex.Lock()
	tlb.TLBCpu.PID = datos.PID
	tlb.TLBCpu.Mutex.Unlock()

	variables.InicioMutex.Lock()
	variables.InicioRafaga = time.Now()
	variables.InicioMutex.Unlock()

	tlb.TLBCpu.LimpiarTLB()

	cache.CacheCPU.LimpiarCache()

	interrupcion.Set(false)

	err = CicloDeInstruccion(datos)

	if err != nil {
		jsonR.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonR.RespondWithJSON(w, http.StatusOK, "Procesos recibido")
}

func CicloDeInstruccion(interfaz globals.InterfazProceso) error {
	for !interrupcion.Get() {
		instruccion, err := Fetch(interfaz)
		if err != nil {
			return fmt.Errorf("error al solicitar instrucción a memoria: %v", http.StatusInternalServerError)
		}

		instruccionDecodificada, err := Decode(instruccion)
		if err != nil {
			return fmt.Errorf("error al decodificar la instrucción: %v", http.StatusInternalServerError)
		}

		slog.Debug(fmt.Sprintf("Instruccion: %v", instruccionDecodificada.Codigo))

		err = Execute(instruccionDecodificada, &interfaz)
		if err != nil {
			return fmt.Errorf("error al ejecutar la instrucción: %v", http.StatusInternalServerError)
		}

		var motivo string
		switch instruccionDecodificada.Codigo {
		case "EXIT":
			motivo = "EXIT"
			break 
		case "IO":
			motivo = "BLOCKED"
			break
		case "DUMP_MEMORY":
			motivo = "BLOCKED"
			break
		default:
			motivo = "PROXIMA_INSTRUCCION"
			break
		}

		variables.InicioMutex.Lock()
		duracion := time.Since(variables.InicioRafaga)
		variables.InicioMutex.Unlock()

		variables.RafagaMutex.Lock()
		variables.RafagaReal = float64(duracion.Nanoseconds()) / 1e6
		rafagaReal := variables.RafagaReal
		variables.RafagaMutex.Unlock()

		respuesta := globals.RespuestaCPU{
			PID:        interfaz.PID,
			PC:         interfaz.PC,
			Motivo:     motivo,
			CpuId:      variables.IdCpu,
			RafagaReal: rafagaReal,
		}

		err = funciones.EnviarRespuestaAKernel(respuesta)
		if err != nil {
			return fmt.Errorf("error al enviar la respuesta a Kernel: %v", err.Error())
		}

		if motivo == "BLOCKED" || motivo == "EXIT" {
			break
		}

		time.Sleep(time.Duration(300) * time.Millisecond)

		err = CheckInterrupt(interfaz)
		if err != nil {
			return fmt.Errorf("error al hacer el check interrupt: %v", http.StatusInternalServerError)
		}
	}

	return nil
}
