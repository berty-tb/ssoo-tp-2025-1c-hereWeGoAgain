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

var PageSize uint = 16 // Por ahora lo pongo acá, habría que ver donde ubicarlo

var ContadorDeRafaga int = 0
var ContadorMutex = sync.Mutex{}
