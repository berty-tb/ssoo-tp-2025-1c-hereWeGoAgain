package funciones

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

// asumimos que existirá un directorio donde cada archivo será un pseudocódigo asociado a un pid
// el nombre del archivo será pseudocodigo_<pid>.txt
// por ejemplo: pseudocodigo_1.txt, pseudocodigo_2.txt, etc.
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
func HandleInstructionRequest(memoria map[int][]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

		pidStr := query.Get("PID")
		pcStr := query.Get("PC")

		pid, err1 := strconv.Atoi(pidStr)
		pc, err2 := strconv.Atoi(pcStr)

		if err1 != nil || err2 != nil {
			globals.RespondWithJSON(w, http.StatusBadRequest, map[string]string{"error": "Parámetros inválidos"})
			return
		}

		instrucciones, existe := memoria[pid]
		if !existe {
			globals.RespondWithJSON(w, http.StatusNotFound, map[string]string{"error": fmt.Sprintf("PID %d no encontrado", pid)})
			return
		}

		if pc < 0 || pc >= len(instrucciones) {
			globals.RespondWithJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("PC %d fuera de rango", pc)})
			return
		}

		instruccion := instrucciones[pc]

		respuesta := map[string]interface{}{
			"instruccion": instruccion,
			"pid":         pid,
			"pc":          pc,
		}

		globals.RespondWithJSON(w, http.StatusOK, respuesta)
	}
}

// Iniciar proceso
/*func HandlerIniciarProceso(instrucciones map[uint][]string) func(w http.ResponseWriter, r *http.Request) {
	func() {

	}
}*/
