package structs

type PCB struct {
	PID uint
	PC  uint
	ME  []Estado //un listado de estados contabilizando la cantidad de veces que el proceso estuvo en cada uno de ellos
	MT  []Tiempo //un listado con los tiempos en los que permaneció el proceso en cada estado
}

type Tiempo uint
type Estado string

const (
	NEW          Estado = "NEW"
	READY        Estado = "READY"
	EXEC         Estado = "EXEC"
	BLOCKED      Estado = "BLOCKED"
	SUSP_BLOCKED Estado = "SUSP_BLOCKED"
	SUSP_READY   Estado = "SUSP_READY"
	EXIT         Estado = "EXIT"
)
