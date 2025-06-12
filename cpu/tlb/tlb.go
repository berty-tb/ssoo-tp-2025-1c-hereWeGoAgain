package tlb

type EntradaTLB struct {
	Pagina uint
	Frame  uint
}

type RespuestaTLB bool

const (
	TLBHit  RespuestaTLB = true
	TLBMiss RespuestaTLB = false
)
