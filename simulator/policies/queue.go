package policies

import "sofinal/simulator/process"

const Levels = 3

type queue []*process.Process

func (q *queue) push(p *process.Process) { *q = append(*q, p) }

func (q *queue) popAt(i int) *process.Process {
	p := (*q)[i]
	*q = append((*q)[:i], (*q)[i+1:]...)
	return p
}

func (q *queue) remove(p *process.Process) bool {
	for i, x := range *q {
		if x == p {
			q.popAt(i)
			return true
		}
	}
	return false
}

func (q queue) pids() []int {
	ids := make([]int, len(q))
	for i, p := range q {
		ids[i] = p.PID
	}
	return ids
}

// acha o "melhor" da fila. como só troca se for estritamente melhor,
// no empate ganha quem chegou primeiro
func (q queue) best(less func(a, b *process.Process) bool) int {
	best := -1
	for i, p := range q {
		if best < 0 || less(p, q[best]) {
			best = i
		}
	}
	return best
}

func clampLevel(v int) int {
	if v < 0 {
		return 0
	}
	if v >= Levels {
		return Levels - 1
	}
	return v
}
