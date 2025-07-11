package cicloInstruccion

import (
	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/interrupcion"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"log"
)

func CheckInterrupt(interfazProceso globals.InterfazProceso) error {
	if interrupcion.Get() {
		log.Printf("## Llega interrupción al puerto Interrupt\n")

		respuesta := globals.RespuestaCPU{
			PID:        interfazProceso.PID,
			PC:         interfazProceso.PC,
			Motivo:     "INTERRUPCION",
			CpuId:      variables.IdCpu,
			RafagaReal: variables.RafagaReal, //antes no se mandaba esto, preguntar a goncho
		}

		err := funciones.EnviarRespuestaAKernel(respuesta)
		if err != nil {
			log.Printf("Error al enviar la respuesta al Kernel (INTERRUPCION): %v", err)
		}

	}
	return nil
}
