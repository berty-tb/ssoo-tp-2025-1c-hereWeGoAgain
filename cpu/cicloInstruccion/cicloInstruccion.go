package cicloInstruccion

import (
	"encoding/json"
	"fmt"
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
		http.Error(w, "Error al hacer el ciclo de instrucción: ", http.StatusInternalServerError)
	}

}

func CicloDeInstruccion(interfaz globals.InterfazProceso) error {
	for !variables.Interrupcion {
		time.Sleep(7000 * time.Millisecond)
		fmt.Printf("\n---------------------------------------\n")
		fmt.Printf("ANTES DEL CICLO: PC=%d\n", interfaz.PC)

		instruccion, err := Fetch(interfaz)
		if err != nil {
			return fmt.Errorf("Error al solicitar instrucción a memoria: ", http.StatusInternalServerError)
		}

		instruccionDecodificada, err := Decode(instruccion)
		if err != nil {
			return fmt.Errorf("Error al decodificar la instrucción: ", http.StatusInternalServerError)
		}

		err = Execute(instruccionDecodificada, &interfaz)
		if err != nil {
			return fmt.Errorf("Error al ejecutar la instrucción: ", http.StatusInternalServerError)
		}

		err = CheckInterrupt(interfaz)
		if err != nil {
			return fmt.Errorf("Error al hacer el check interrupt: ", http.StatusInternalServerError)
		}
		fmt.Printf("Ciclo de instrucción cumplido\n")
		fmt.Printf("FINAL DEL CICLO: PC = %d\n", interfaz.PC)
	}
	return nil
}
