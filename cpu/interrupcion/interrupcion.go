package interrupcion

import (
	"sync"
)

var Interrupcion = false

var InterrupcionMutex sync.Mutex

func Set(valor bool) {
	InterrupcionMutex.Lock()
	Interrupcion = valor
	InterrupcionMutex.Unlock()
}

func Get() bool {
	InterrupcionMutex.Lock()
	defer InterrupcionMutex.Unlock()
	return Interrupcion
}
