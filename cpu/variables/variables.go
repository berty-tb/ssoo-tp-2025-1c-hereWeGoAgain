package variables

import (
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/cache"
	"github.com/sisoputnfrba/tp-golang/cpu/tlb"
	"github.com/sisoputnfrba/tp-golang/utils/globals"
)

var CPUConfig globals.CPU

var CPUClient = http.Client{}

var IdCpu string

var TLB tlb.TLB

var Cache cache.Cache

var PageSize uint = 64 // Por ahora lo pongo acá, habría que ver donde ubicarlo
