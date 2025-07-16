package syscalls

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/funciones"

	"github.com/sisoputnfrba/tp-golang/kernel/variables"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

func DumpMemory(pcb *structs.PCB) {
	pcb.Mutex.Lock()
	pid := pcb.PID
	pcb.Mutex.Unlock()

	funciones.SetBlocked(pcb)
	err := SolicitarDumpMemoryAMemoria(pid)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al notificarle DUMP_MEMORY a memoria"))
		funciones.FinalizarProceso(pcb.PID)
		return
	}
	funciones.SacarDeColaPorPID(funciones.ColaBlocked, pcb.PID)
	funciones.SetReady(pcb)
}

func SolicitarDumpMemoryAMemoria(pid uint) error {
	url := fmt.Sprintf("http://%v:%v/dump?PID=%v", variables.KernelConfig.IpMemory, variables.KernelConfig.PortMemory, pid)

	req, err := http.Post(url, "", nil)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al realizar la query a memoria"))
		return err
	}
	defer req.Body.Close()

	if req.StatusCode != http.StatusOK {
		return fmt.Errorf("La memoria respondió con error: %v", req.StatusCode)
	}

	return nil
}
