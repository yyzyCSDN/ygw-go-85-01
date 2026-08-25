package overflow

type Policy struct {
	OverflowLevel float64
	RecoverLevel  float64
	Hysteresis    float64
}

func (p Policy) Normalize() Policy {
	if p.OverflowLevel <= 0 {
		p.OverflowLevel = 4.5
	}
	if p.RecoverLevel <= 0 {
		p.RecoverLevel = 3.2
	}
	if p.Hysteresis < 0 {
		p.Hysteresis = 0.4
	}
	return p
}

