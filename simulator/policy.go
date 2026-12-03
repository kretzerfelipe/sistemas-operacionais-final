package simulator

import "sofinal/simulator/policies"

// mesma ideia: atalhos pras políticas que ficam na pasta policies
type Policy = policies.Policy

const (
	FIFO            = policies.FIFO
	SJF             = policies.SJF
	Cooperative     = policies.Cooperative
	RoundRobin      = policies.RoundRobin
	Priority        = policies.Priority
	PriorityDynamic = policies.PriorityDynamic
	MultiQueue      = policies.MultiQueue
	Feedback        = policies.Feedback
)

var AllPolicies = policies.All
