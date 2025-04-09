package funciones

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
)

// Iniciar proceso
func HandlerIniciarProceso(instrucciones map[uint][]string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		type parameters struct {
			PID uint `json:"PID"`
		}

		decoder := json.NewDecoder(r.Body)

		params := parameters{}
		err := decoder.Decode(&params)
		if err != nil {
			jsonR.RespondWithError(w, 400, "Error al decodificar el mensaje")
		}

		LeerPseudocodigo(params.PID, instrucciones)

		type paramResponse struct {
			PID    uint   `json:"PID"`
			Estado string `json:"Estado"`
		}

		var process paramResponse = paramResponse{PID: params.PID, Estado: "NEW"}
		answer, err := json.Marshal(process)

		if err != nil {
			jsonR.RespondWithError(w, 400, fmt.Sprintf("Error al codificar el mensaje: %s", err.Error()))
			return
		}

		w.Write(answer)
	}
}

/*
Funcion para leer el pseudocodigo de un archivo y cargar instrucciones en un map

	asumimos que existirá un directorio donde cada archivo será un pseudocódigo asociado a un pid
	el nombre del archivo será pseudocodigo_<pid>.txt
	por ejemplo: pseudocodigo_1.txt, pseudocodigo_2.txt, etc.
*/
func LeerPseudocodigo(pid uint, memoria map[uint][]string) error {
	fileName := fmt.Sprintf("pseudocodigo_%d.txt", pid)

	file, err := os.Open(fileName)
	if err != nil {
		return err
	}
	defer file.Close()

	var instrucciones []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		instrucciones = append(instrucciones, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	memoria[pid] = instrucciones // ✅ Cargamos el slice en el map
	return nil
}

/*Manejar pedido de instruccion de la CPU*/
func HandleInstructionRequest(memoria map[uint][]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

		pidStr := query.Get("PID")
		pcStr := query.Get("PC")

		pid, err1 := strconv.Atoi(pidStr)
		pc, err2 := strconv.Atoi(pcStr)

		if err1 != nil || err2 != nil {
			jsonR.RespondWithJSON(w, http.StatusBadRequest, map[string]string{"error": "Parámetros inválidos"})
			return
		}

		instrucciones, existe := memoria[uint(pid)]
		if !existe {
			jsonR.RespondWithJSON(w, http.StatusNotFound, map[string]string{"error": fmt.Sprintf("PID %d no encontrado", pid)})
			return
		}

		if pc < 0 || pc >= len(instrucciones) {
			jsonR.RespondWithJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("PC %d fuera de rango", pc)})
			return
		}

		instruccion := instrucciones[pc]

		respuesta := map[string]any{
			"instruccion": instruccion,
			"pid":         pid,
			"pc":          pc,
		}

		jsonR.RespondWithJSON(w, http.StatusOK, respuesta)
	}
}
