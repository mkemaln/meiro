package round

type Round struct {
	used int
	max  int
}

func New(max int) *Round {
	if max < 1 {
		max = 3
	}
	return &Round{max: max}
}

func (r *Round) Use() int {
	if r.used >= r.max {
		return 0
	}
	r.used++
	return r.used
}

func (r *Round) Remaining() int { return r.max - r.used }
func (r *Round) Used() int      { return r.used }
func (r *Round) Reset()         { r.used = 0 }
