package policies

import "sofinal/simulator/process"

type mlfqSched struct {
	q       [Levels]queue
	quantum int
}

func (s *mlfqSched) Add(p *process.Process) {
	p.Level = clampLevel(p.Level)
	s.q[p.Level].push(p)
}

func (s *mlfqSched) Requeue(p *process.Process, why string) {
	// usou o quantum inteiro = parece CPU-bound, então desce um nível
	if why == "timerunout" && p.Level < Levels-1 {
		p.Level++
	}
	s.Add(p)
}

func (s *mlfqSched) Remove(p *process.Process) {
	for i := range s.q {
		if s.q[i].remove(p) {
			return
		}
	}
}

func (s *mlfqSched) Queues() [][]int {
	out := make([][]int, Levels)
	for i := range s.q {
		out[i] = s.q[i].pids()
	}
	return out
}

func (s *mlfqSched) QueueNames() []string {
	return []string{"Fila 1 (FIFO, menor quantum)", "Fila 2 (FIFO)", "Fila 3 (circular, maior quantum)"}
}

func (s *mlfqSched) Pick() *process.Process {
	for i := range s.q {
		if len(s.q[i]) > 0 {
			return s.q[i].popAt(0)
		}
	}
	return nil
}

func (s *mlfqSched) Preempt(running *process.Process, used int) (bool, string) {
	for i := 0; i < running.Level; i++ {
		if len(s.q[i]) > 0 {
			return true, "preempt"
		}
	}
	// o quantum dobra a cada nível pra baixo (q, 2q, 4q)
	if used >= s.quantum<<uint(running.Level) {
		return true, "timerunout"
	}
	return false, ""
}
