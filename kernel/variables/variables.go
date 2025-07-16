package variables

import (
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

var KernelConfig globals.Kernel
var KernelClient = http.Client{}

var PCBAsociados = make(map[uint]*structs.PCB)
var ProcesoAsociados = make(map[uint]structs.Proceso)
var PIDLibre uint

var IOs = make(map[string]*globals.RecursoIO) // clave: "DISCO", "IMPRESORA", etc.

var InstanciasCPU = make(map[string]*globals.InterfazCPU)
var ProcesosEnEjecucion = make(map[string]*structs.PCB)

var LargoPlazoIniciado = make(chan struct{})
var SRTPendientes = make(map[string]*structs.PCB)

var IoMutex sync.RWMutex
var CPUPoolMutex sync.RWMutex
var PCBmutex sync.Mutex
var ProcAsociadosMutex sync.Mutex
var PIDLibreMutex sync.Mutex
var ProcEjecMutex sync.Mutex
var SRTMutex sync.Mutex
