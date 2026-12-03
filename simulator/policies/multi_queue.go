package policies

import "sofinal/simulator/process"

// múltiplas filas: o processo fica sempre na fila dele, não muda
type mqSched struct {
	q       [Levels]queue
	quantum int
}

func (s *mqSched) Add(p *process.Process)               { s.q[clampLevel(p.Queue)].push(p) }
func (s *mqSched) Requeue(p *process.Process, _ string) { s.Add(p) }

func (s *mqSched) Remove(p *process.Process) {
	for i := range s.q {
		if s.q[i].remove(p) {
			return
		}
	}
}

func (s *mqSched) Queues() [][]int {
	out := make([][]int, Levels)
	for i := range s.q {
		out[i] = s.q[i].pids()
	}
	return out
}

func (s *mqSched) QueueNames() []string {
	return []string{"Sistema (FIFO)", "Interativos (circular)", "Batch (FIFO)"}
}

func (s *mqSched) Pick() *process.Process {
	for i := range s.q {
		if len(s.q[i]) > 0 {
			return s.q[i].popAt(0)
		}
	}
	return nil
}

func (s *mqSched) Preempt(running *process.Process, used int) (bool, string) {
	own := clampLevel(running.Queue)
	// chegou alguém numa fila acima da minha, saio na hora
	for i := 0; i < own; i++ {
		if len(s.q[i]) > 0 {
			return true, "preempt"
		}
	}
	// só a fila 1 (interativos) usa quantum
	if own == 1 && used >= s.quantum {
		return true, "timerunout"
	}
	return false, ""
}
