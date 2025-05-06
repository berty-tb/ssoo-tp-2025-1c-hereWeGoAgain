package cicloInstruccion

import (
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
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

	err = Execute(instruccionDecodificada, interfazProceso)
	if err != nil {
		http.Error(w, "Error decodificando JSON", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Proceso recibido"))
}
