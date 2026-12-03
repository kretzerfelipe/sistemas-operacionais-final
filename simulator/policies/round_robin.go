package policies

import "sofinal/simulator/process"

type rrSched struct {
	q       queue
	quantum int
}

func (s *rrSched) Add(p *process.Process)               { s.q.push(p) }
func (s *rrSched) Requeue(p *process.Process, _ string) { s.q.push(p) }
func (s *rrSched) Remove(p *process.Process)            { s.q.remove(p) }
func (s *rrSched) Queues() [][]int                      { return [][]int{s.q.pids()} }
func (s *rrSched) QueueNames() []string                 { return []string{"Prontos (circular)"} }

func (s *rrSched) Pick() *process.Process {
	if len(s.q) == 0 {
		return nil
	}
	return s.q.popAt(0)
}

// gastou o quantum todo, vai pro fim da fila
func (s *rrSched) Preempt(_ *process.Process, used int) (bool, string) {
	return used >= s.quantum, "timerunout"
}
