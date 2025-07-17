package handlers

import (
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"log/slog"
	"net/http"
)

func HandleInterfazCPU(w http.ResponseWriter, r *http.Request) {
	var interfaz globals.InterfazCPU
	err := json.NewDecoder(r.Body).Decode(&interfaz)
	if err != nil {
		http.Error(w, "Error al decodificar el body", http.StatusBadRequest)
		return
	}

	cpuID := interfaz.ID
	variables.CPUPoolMutex.Lock()
	variables.InstanciasCPU[cpuID] = &interfaz
	variables.CPUPoolMutex.Unlock()

	slog.Info(fmt.Sprintf("Kernel - CPU `%s` conectada desde IP: %s, Puerto: %d", interfaz.ID, interfaz.IP, interfaz.Puerto))

	jsonR.RespondWithJSON(w, 200, "CPU conectada")
}
