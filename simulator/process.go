package simulator

import "sofinal/simulator/process"

// só atalhos, pra quem usa o pacote simulator não precisar importar o process
type State = process.State

type Process = process.Process

const (
	New        = process.New
	Ready      = process.Ready
	Running    = process.Running
	Waiting    = process.Waiting
	Terminated = process.Terminated
	Suspended  = process.Suspended
)

var NewProcess = process.NewProcess
