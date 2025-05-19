package variables

import (
	"net/http"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

var KernelConfig globals.Kernel

var KernelClient = http.Client{}

var PIDLibre uint

var IOmodules = make(map[string]globals.InterfazIO) // Mapa para registrar los módulos IO
var IOExecuting = make(map[string]*structs.PCB)     // Proceso ejecutando IO por módulo
var IOBlockedCola = make(map[string][]*structs.PCB) // Cola de bloqueados por módulo IO

// TODO: manejar como iomodules/ioexecuting/ioblockedcola
// o hacerlo con otro campo en el struct
var InstanciasCPU = make(map[string]globals.InterfazCPU)

var PCBAsociados = make(map[uint]*structs.PCB)        //Le das un PID -> te devuelve el PCB asociado
var ProcesoAsociados = make(map[uint]structs.Proceso) //Le das un PID -> te devuelve el Proceso (recordar: tiene path y size)
