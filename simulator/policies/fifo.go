package policies

import "sofinal/simulator/process"

type fifoSched struct{ q queue }

func (s *fifoSched) Add(p *process.Process)               { s.q.push(p) }
func (s *fifoSched) Requeue(p *process.Process, _ string) { s.q.push(p) }
func (s *fifoSched) Remove(p *process.Process)            { s.q.remove(p) }
func (s *fifoSched) Queues() [][]int                      { return [][]int{s.q.pids()} }
func (s *fifoSched) QueueNames() []string                 { return []string{"Prontos (FIFO)"} }

func (s *fifoSched) Pick() *process.Process {
	if len(s.q) == 0 {
		return nil
	}
	return s.q.popAt(0)
}

// FIFO não tira ninguém da CPU, roda até acabar ou bloquear
func (s *fifoSched) Preempt(_ *process.Process, _ int) (bool, string) { return false, "" }
