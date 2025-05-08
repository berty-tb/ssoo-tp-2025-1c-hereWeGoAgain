package variables

import (
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"os"
)

var MemoryConfig globals.Memory

var Procesos = make(map[uint]*globals.Proceso)

var UserMemory *globals.UserMemory
var Marcos []globals.Frame
var BitMap []bool
var Instrucciones = make(map[uint][]string)
var Metricas = make(map[uint]globals.ProcessMetrics)
var SwapTable = make(map[uint]map[uint]globals.EntradaSwap) // PID -> NroPagina -> EntradaSwap
var PaginaLibre int                                         // offset libre actual en el archivo
var SwapFile *os.File
