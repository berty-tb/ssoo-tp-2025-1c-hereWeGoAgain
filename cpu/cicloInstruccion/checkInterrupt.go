package cicloInstruccion

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/interrupcion"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"log/slog"
)

func CheckInterrupt(interfazProceso globals.InterfazProceso) error {
	if interrupcion.Get() {
		slog.Info(fmt.Sprintf("## Llega interrupción al puerto Interrupt"))

		variables.RafagaMutex.Lock()
		rafaga := variables.RafagaReal
		variables.RafagaMutex.Unlock()

		respuesta := globals.RespuestaCPU{
			PID:        interfazProceso.PID,
			PC:         interfazProceso.PC,
			Motivo:     "INTERRUPCION",
			CpuId:      variables.IdCpu,
			RafagaReal: rafaga,
		}

		err := funciones.EnviarRespuestaAKernel(respuesta)
		if err != nil {
			slog.Error(fmt.Sprintf("Error al enviar la respuesta al Kernel (INTERRUPCION): %v", err))
		}
	}
	return nil
}
