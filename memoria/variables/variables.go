package variables

import "github.com/sisoputnfrba/tp-golang/utils/globals"

var MemoryConfig globals.Memory
var TablaIDCounter = 0
var Tablas = make(map[int]*globals.TablaPagina)
var Procesos = make(map[uint]globals.Proceso)
var UserMemory *globals.UserMemory
