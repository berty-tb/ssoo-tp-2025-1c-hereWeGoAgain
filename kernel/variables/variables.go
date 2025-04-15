package variables

import (
	"net/http"

	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

var KernelConfig globals.Kernel

var KernelClient = http.Client{}

var PIDLibre uint
