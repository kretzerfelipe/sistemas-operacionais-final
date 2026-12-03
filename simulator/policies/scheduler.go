package policies

import "sofinal/simulator/process"

// toda política tem que saber fazer essas coisas, aí o engine não precisa saber qual é
type Scheduler interface {
	Add(p *process.Process)
	// volta pra fila, o why diz o motivo (acabou o quantum, preempção, cedeu a CPU)
	Requeue(p *process.Process, why string)
	Pick() *process.Process
	Preempt(running *process.Process, used int) (bool, string)
	Remove(p *process.Process)
	Queues() [][]int
	QueueNames() []string
}

func New(policy Policy, quantum int) Scheduler {
	switch policy {
	// cooperativo usa a mesma fila do FIFO, o yield é tratado la no engine
	case FIFO, Cooperative:
		return &fifoSched{}
	case SJF:
		return &sjfSched{}
	case RoundRobin:
		return &rrSched{quantum: quantum}
	// mesma coisa aqui, o que muda a prioridade na dinâmica é o engine
	case Priority, PriorityDynamic:
		return &prioSched{}
	case MultiQueue:
		return &mqSched{quantum: quantum}
	case Feedback:
		return &mlfqSched{quantum: quantum}
	}
	return nil
}
