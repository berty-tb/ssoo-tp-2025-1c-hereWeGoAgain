package variables

import (
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

var KernelConfig globals.Kernel
var KernelClient = http.Client{}
var PIDLibre uint

var IOs = make(map[string]*globals.InterfazIO)
var IoMutex sync.RWMutex

var InstanciasCPU = make(map[string]globals.InterfazCPU)

var PCBAsociados = make(map[uint]*structs.PCB)        //Le das un PID -> te devuelve el PCB asociado
var ProcesoAsociados = make(map[uint]structs.Proceso) //Le das un PID -> te devuelve el Proceso (recordar: tiene path y size)

var ProcesosEnEjecucion = make(map[uint]*structs.PCB)
