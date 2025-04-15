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

// HandlerIniciarProceso Iniciar proceso
func HandlerIniciarProceso(instrucciones map[uint][]string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		type parameters struct {
			PID  uint   `json:"PID"`
			Path string `json:"Path"`
		}

		decoder := json.NewDecoder(r.Body)

		params := parameters{}
		err := decoder.Decode(&params)
		if err != nil {
			jsonR.RespondWithError(w, 400, "Error al decodificar el mensaje")
		}

		err = LeerPseudocodigo(params.PID, params.Path, instrucciones)
		if err != nil {
			jsonR.RespondWithError(w, 400, err.Error())
		}

		type paramResponse struct {
			PID    uint   `json:"PID"`
			Estado string `json:"Estado"`
		}

		var process = paramResponse{PID: params.PID, Estado: "NEW"}
		answer, err := json.Marshal(process)

		if err != nil {
			jsonR.RespondWithError(w, 400, fmt.Sprintf("Error al codificar el mensaje: %s", err.Error()))
			return
		}

		// TODO:
		//QUIERO CAMBIAR ESTO PARA UTILIZAR LA FUNCION RESPONDER CON JSON
		//jsonR.RespondWithJSON(w, http.StatusOK, answer) -> Hay que crear una funcion que cambie el formato json!!!!!
		w.WriteHeader(http.StatusOK)
		w.Write(answer)
	}
}

/*
LeerPseudocodigo Funcion para leer el pseudocodigo de un archivo y cargar instrucciones en un map

	asumimos que existirá un directorio donde cada archivo será un pseudocódigo asociado a un pid
	el nombre del archivo será pseudocodigo_<pid>.txt
	por ejemplo: pseudocodigo_1.txt, pseudocodigo_2.txt, etc.
*/
func LeerPseudocodigo(pid uint, path string, memoria map[uint][]string) error {
	fileName := fmt.Sprintf("pseudocodigo_%d.txt", pid)

	file, err := os.Open(fileName)
	if err != nil {
		fmt.Printf("[ERROR] PID: %d - Error al abrir el archivo %s: %s\n", pid, fileName, err.Error())
		return err
	}
	defer file.Close()

	var instrucciones []string
	scanner := bufio.NewScanner(file) // devuelve las lineas del file hasta cada salto de linea
	for scanner.Scan() {
		instrucciones = append(instrucciones, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	fmt.Printf("[DEBUG] PID: %d - Instrucciones cargadas (%d): %v\n", pid, len(instrucciones), instrucciones)

	memoria[pid] = instrucciones // ✅ Cargamos el slice en el map
	return nil
}

/*HandleInstructionRequest Manejar pedido de instruccion de la CPU*/
func HandleInstructionRequest(memoria map[uint][]string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

		pidStr := query.Get("PID")
		pcStr := query.Get("PC")

		pid, err1 := strconv.Atoi(pidStr)
		pc, err2 := strconv.Atoi(pcStr)

		if err1 != nil || err2 != nil {
			jsonR.RespondWithError(w, http.StatusBadRequest, "Error al decodificar el mensaje")
			return
		}

		instrucciones, error := memoria[uint(pid)]
		if !error {
			jsonR.RespondWithError(w, http.StatusNotFound, fmt.Sprintf("No se encontró el PID %d", pid))
			return
		}

		if pc < 0 || pc >= len(instrucciones) {
			jsonR.RespondWithError(w, http.StatusBadRequest, fmt.Sprintf("error: PC %d fuera de rango", pc))
			return
		}

		instruccion := instrucciones[pc]

		type respuesta struct {
			PID         uint   `json:"PID"`
			PC          uint   `json:"PC"`
			Instruccion string `json:"Instruccion"`
		}

		answer := respuesta{
			PID:         uint(pid),
			PC:          uint(pc),
			Instruccion: instruccion,
		}

		instAnswers, err := json.Marshal(answer) // Lo que se le manda a la CPU

		if err != nil {
			jsonR.RespondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Error al codificar el mensaje: %s", err.Error()))
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write(instAnswers)
		// TODO: responder así
		// jsonR.RespondWithJSON(w, 200, answer)
	}
}
