package structs

type PCB struct {
	PID uint
	PC  uint
	ME  MetericasEstado
	MT  MetericasTemporales
}

type Tiempo float32
type Estado string

type MetericasEstado struct {
	TimesNew         uint
	TimesReady       uint
	TimesExec        uint
	TimesExit        uint
	TimesBlocked     uint
	TimesSuspBlocked uint
	TimesSuspReady   uint
}

type MetericasTemporales struct {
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
