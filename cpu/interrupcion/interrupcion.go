package interrupcion

import (
	"sync"
)

var Interrupcion = false

var InterrupcionMutex sync.Mutex

func Set(valor bool) {
	InterrupcionMutex.Lock()
	defer InterrupcionMutex.Unlock()
	Interrupcion = valor
}

func Get() bool {
	InterrupcionMutex.Lock()
	defer InterrupcionMutex.Unlock()
	return Interrupcion
}
