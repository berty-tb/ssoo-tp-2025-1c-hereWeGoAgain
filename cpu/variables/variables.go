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

var PageSize int

var InicioRafaga time.Time
var RafagaReal float64
var RafagaMutex = sync.Mutex{}
var InicioMutex sync.Mutex
