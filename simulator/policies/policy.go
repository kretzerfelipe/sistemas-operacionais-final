package policies

type Policy string

const (
	FIFO            Policy = "fifo"
	SJF             Policy = "sjf"
	Cooperative     Policy = "coop"
	RoundRobin      Policy = "rr"
	Priority        Policy = "priority"
	PriorityDynamic Policy = "priority-dyn"
	MultiQueue      Policy = "mq"
	Feedback        Policy = "mlfq"
)

var All = []Policy{FIFO, SJF, Cooperative, RoundRobin, Priority, PriorityDynamic, MultiQueue, Feedback}
