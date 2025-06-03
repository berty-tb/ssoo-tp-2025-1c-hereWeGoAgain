package cicloInstruccion

import (
	"fmt"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/funciones"
	"github.com/sisoputnfrba/tp-golang/cpu/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

func CheckInterrupt(interfazProceso globals.InterfazProceso) error {
	if variables.Interrupcion {
		respuesta := globals.RespuestaCPU{
			PID:    interfazProceso.PID,
			PC:     interfazProceso.PC,
			Motivo: "MOTIVO",
		}

		err := funciones.EnviarRespuestaAKernel(respuesta)
		if err != nil {
			return fmt.Errorf("Error al enviar la respuesta e Kernel: %v", http.StatusInternalServerError)
		}
	}
	return nil
}
