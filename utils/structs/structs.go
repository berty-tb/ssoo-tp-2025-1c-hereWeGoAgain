package structs

import "sync"

type Proceso struct {
	PCB  *PCB
	Path string
	Size uint
}

type PCB struct {
	PID                   uint
	PC                    uint
	ME                    MetricasEstado
	MT                    MetricasTemporales
	EstimacionRafaga      float64
	RafagaEjecutadaActual float64
	UltimoCambioEstado    int64
	EstadoActual          Estado
	Mutex                 sync.Mutex
}

type Tiempo float32
type Estado string

type MetricasEstado struct {
	TimesNew         uint
	TimesReady       uint
	TimesExec        uint
	TimesExit        uint
	TimesBlocked     uint
	TimesSuspBlocked uint
	TimesSuspReady   uint
}

type MetricasTemporales struct {
	TimeSpentNew         float32
	TimeSpentReady       float32
	TimeSpentExec        float32
	TimeSpentExit        float32
	TimeSpentBlocked     float32
	TimeSpentSuspBlocked float32
	TimeSpentSuspReady   float32
}

const (
	NEW          Estado = "NEW"
	READY        Estado = "READY"
	EXEC         Estado = "EXEC"
	BLOCKED      Estado = "BLOCKED"
	SUSP_BLOCKED Estado = "SUSP_BLOCKED"
	SUSP_READY   Estado = "SUSP_READY"
	EXIT         Estado = "EXIT"
)
