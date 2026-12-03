package policies

import "sofinal/simulator/process"

type prioSched struct{ q queue }

func (s *prioSched) Add(p *process.Process)               { s.q.push(p) }
func (s *prioSched) Requeue(p *process.Process, _ string) { s.q.push(p) }
func (s *prioSched) Remove(p *process.Process)            { s.q.remove(p) }
func (s *prioSched) Queues() [][]int                      { return [][]int{s.q.pids()} }
func (s *prioSched) QueueNames() []string                 { return []string{"Prontos (por prioridade)"} }

// cuidado: número menor é prioridade maior
func lowerPriority(a, b *process.Process) bool { return a.DynPriority < b.DynPriority }

func (s *prioSched) Pick() *process.Process {
	i := s.q.best(lowerPriority)
	if i < 0 {
		return nil
	}
	return s.q.popAt(i)
}

// só tira se tiver alguém realmente melhor na fila, empate não conta
func (s *prioSched) Preempt(running *process.Process, _ int) (bool, string) {
	i := s.q.best(lowerPriority)
	return i >= 0 && s.q[i].DynPriority < running.DynPriority, "preempt"
}
