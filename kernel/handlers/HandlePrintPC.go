package handlers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/jsonR"
	"net/http"
	"strconv"
)

func HandlePrintPC(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	pidstr := query.Get("pid")

	pid, err := strconv.Atoi(pidstr)

	if err != nil {
		http.Error(w, "Invalid pid", http.StatusBadRequest)
		return
	}

	variables.PCBmutex.Lock()
	proceso := variables.PCBAsociados[uint(pid)]
	variables.PCBmutex.Unlock()
	
	fmt.Println("PC post goto: ", proceso.PC)

	jsonR.RespondWithJSON(w, 200, "pc modificado correctamente")
}
