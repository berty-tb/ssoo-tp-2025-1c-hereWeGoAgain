package variables

import (
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

var CPUConfig globals.CPU

var CPUClient = http.Client{}

var Interrupcion bool = false

var InterrupcionMutex sync.Mutex
