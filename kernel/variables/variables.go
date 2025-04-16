package variables

import (
	"net/http"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"github.com/sisoputnfrba/tp-golang/utils/structs"
)

var KernelConfig globals.Kernel

var KernelClient = http.Client{}

var PIDLibre uint

var PCBsActivos []structs.PCB
var IOmodules = make(map[string]globals.InterfazIO) // mapa para registrar los módulos IO
