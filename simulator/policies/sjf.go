package policies

import "sofinal/simulator/process"

type sjfSched struct{ q queue }

func (s *sjfSched) Add(p *process.Process)               { s.q.push(p) }
func (s *sjfSched) Requeue(p *process.Process, _ string) { s.q.push(p) }
func (s *sjfSched) Remove(p *process.Process)            { s.q.remove(p) }
func (s *sjfSched) Queues() [][]int                      { return [][]int{s.q.pids()} }
func (s *sjfSched) QueueNames() []string {
	return []string{"Prontos (menor tempo restante primeiro)"}
}

// pega o que falta menos tempo pra terminar
func (s *sjfSched) Pick() *process.Process {
	i := s.q.best(func(a, b *process.Process) bool { return a.Remaining < b.Remaining })
	if i < 0 {
		return nil
	}
	return s.q.popAt(i)
}

// sem preempção: um processo curto que chega depois tem que esperar
func (s *sjfSched) Preempt(_ *process.Process, _ int) (bool, string) { return false, "" }
