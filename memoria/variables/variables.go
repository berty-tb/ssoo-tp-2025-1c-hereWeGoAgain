package variables

import (
	"github.com/sisoputnfrba/tp-golang/utils/globals"
	"os"
	"sync"
)

var MemoryConfig globals.Memory

var Procesos = make(map[uint]*globals.Proceso)
var UserMemory *globals.UserMemory
var BitMap []bool
var Instrucciones = make(map[uint][]string)
var SwapTable = make(map[uint]map[uint]globals.EntradaSwap) // PID -> NroPagina -> EntradaSwap
var PaginaLibre int                                         // offset libre actual en el archivo
var SwapFile *os.File

var (
	ProcesosMutex       sync.RWMutex
	FramesOcupadosMutex sync.RWMutex
	SwapMutex           sync.RWMutex
	MemoriaMutex        sync.RWMutex
	UserMemoryMutex     sync.RWMutex
	TablaMutex          sync.RWMutex
)
