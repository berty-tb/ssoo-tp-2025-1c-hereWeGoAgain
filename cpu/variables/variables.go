package variables

import (
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/cpu/tlb"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

var CPUConfig globals.CPU

var CPUClient = http.Client{}
var IdCpu string

var Interrupcion = false

var InterrupcionMutex sync.Mutex

var TLB []tlb.EntradaTLB

func InitTLB() {
	TLB = make([]tlb.EntradaTLB, CPUConfig.TlbEntries)
}
