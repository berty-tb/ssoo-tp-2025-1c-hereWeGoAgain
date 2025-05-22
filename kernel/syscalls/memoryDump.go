package syscalls

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func DumpMemory(pcb structs.PCB) {

	pid := pcb.PID
	err := SolicitarDumpMemoryAMemoria(pid)
	if err != nil {
		log.Printf("Error al notificarle DUMP_MEMORY a memoria\n")
	}

}

func SolicitarDumpMemoryAMemoria(pid uint) error {
	url := fmt.Sprintf("http://%v:%v/dump?PID=%v", variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory, pid)

	req, err := http.Post(url, "", nil)
	if err != nil {
		log.Printf("Error al realizar la query a memoria\n")
		return err
	}
	defer req.Body.Close()

	if req.StatusCode != http.StatusOK {
		return fmt.Errorf("La memoria respondió con error: %v", req.StatusCode)
	}

	return nil

}
