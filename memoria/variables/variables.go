package variables

import "github.com/sisoputnfrba/tp-golang/utils/globals"

var MemoryConfig globals.Memory

var Procesos = make(map[uint]globals.Proceso)

var UserMemory *globals.UserMemory
var Tablas = make(map[int]*globals.TablaPagina) // ID => Tabla
var TablaIDCounter = 0
var Marcos []globals.Frame
var BitMap []bool
var Instrucciones = make(map[uint][]string)
var Metricas = make(map[uint]globals.ProcessMetrics)
