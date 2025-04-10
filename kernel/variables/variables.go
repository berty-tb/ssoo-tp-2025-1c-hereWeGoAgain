package variables

import "github.com/sisoputnfrba/tp-golang/utils/globals"

var KernelConfig globals.Kernel
var IOmodules = make(map[string]globals.IO) // mapa para registrar los módulos IO
