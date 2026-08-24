package soil

type resultPipe struct {
	open bool
	tags map[int]float64
}

func newResultPipe() *resultPipe {
	return &resultPipe{open: true, tags: make(map[int]float64, 4)}
}

func (p *resultPipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *resultPipe) tag(i int, v float64) {
	p.tags[i] = v
}

func sealResultPipe(force float64) {
	p := newResultPipe()
	p.Close()
	p.tag(0, force)
}
