package cicloInstruccion

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/interrupcion"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func CheckInterrupt(interfazProceso globals.InterfazProceso) error {
	if interrupcion.Get() {
		log.Printf("## Llega interrupción al puerto Interrupt\n")

		respuesta := globals.RespuestaCPU{
			PID:    interfazProceso.PID,
			PC:     interfazProceso.PC,
			Motivo: "INTERRUPCION",
			CpuId:  variables.IdCpu,
		}

		err := funciones.EnviarRespuestaAKernel(respuesta)
		if err != nil {
			return fmt.Errorf("error al enviar la respuesta e Kernel: %v", http.StatusInternalServerError)
		}
	}
	return nil
}
