package cicloInstruccion

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func CheckInterrupt(interfazProceso globals.InterfazProceso) error {
	if variables.Interrupcion {
		log.Printf("## Llega interrupción al puerto Interrupt\n")

		respuesta := globals.RespuestaCPU{
			PID:    interfazProceso.PID,
			PC:     interfazProceso.PC,
			Motivo: "interrupcion",
			CpuId:  variables.IdCpu,
		}

		err := funciones.EnviarRespuestaAKernel(respuesta)
		if err != nil {
			return fmt.Errorf("error al enviar la respuesta e Kernel: %v", http.StatusInternalServerError)
		}
	}
	return nil
}
