package variables

import (
	"net/http"
	"sync"
	"time"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

var CPUConfig globals.CPU

var CPUClient = http.Client{
	Timeout: 2 * time.Second,
}

var IdCpu string

var PageSize uint = 32 // Por ahora lo pongo acá, habría que ver donde ubicarlo

var InicioRafaga time.Time
var RafagaReal int64
var ContadorMutex = sync.Mutex{}
