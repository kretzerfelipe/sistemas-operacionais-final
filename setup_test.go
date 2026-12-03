package main

import (
	"reflect"
	"strings"
	"testing"
)

func sampleSetup() SimSetup {
	return SimSetup{
		Config: SimConfig{Policy: "mq", Quantum: 3, CPUs: 2, SwitchCost: 1},
		Processes: []ProcessInput{
			{PID: 1, Name: "browser", Priority: 2, Arrival: 0, Burst: 5, Queue: 1},
			{PID: 2, Name: "editor ç ã", Priority: 1, Arrival: 1, Burst: 4, IOAfter: 1, IOTime: 2, Queue: 0},
			{PID: 3, Name: "filho", Arrival: 2, Burst: 3, Queue: 2, PPID: 1},
		},
		Ops: []SimOp{{Tick: 3, PID: 2, Kind: "suspend"}, {Tick: 5, PID: 2, Kind: "resume"}},
	}
}

func TestSetupRoundTrip(t *testing.T) {
	data, err := encodeSetup(sampleSetup())
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeSetup(data)
	if err != nil {
		t.Fatal(err)
	}
	want := sampleSetup()
	want.Version = setupVersion
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestSetupRoundTripReproducesSimulation(t *testing.T) {
	data, err := encodeSetup(sampleSetup())
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := decodeSetup(data)
	if err != nil {
		t.Fatal(err)
	}
	app := &App{}
	original, err := app.Simulate(sampleSetup().Config, sampleSetup().Processes, sampleSetup().Ops)
	if err != nil {
		t.Fatal(err)
	}
	again, err := app.Simulate(loaded.Config, loaded.Processes, loaded.Ops)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(original.Timelines, again.Timelines) || !reflect.DeepEqual(original.Metrics, again.Metrics) {
		t.Errorf("a simulação do modelo importado difere da original")
	}
}

func TestSetupFileIsReadable(t *testing.T) {
	data, err := encodeSetup(sampleSetup())
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{`"version": 1`, `"policy": "mq"`, `"name": "editor ç ã"`, `"kind": "suspend"`} {
		if !strings.Contains(text, want) {
			t.Errorf("arquivo sem %q:\n%s", want, text)
		}
	}
}

func TestSetupEmptyListsStayLists(t *testing.T) {
	setup := SimSetup{Config: SimConfig{Policy: "fifo", CPUs: 1}, Processes: []ProcessInput{{PID: 1, Name: "a", Burst: 2}}}
	data, err := encodeSetup(setup)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"ops": []`) {
		t.Errorf("ops deveria ser uma lista vazia:\n%s", data)
	}

	loaded, err := decodeSetup([]byte(`{"version":1,"config":{"policy":"fifo","cpus":1},"processes":[{"pid":1,"name":"a","burst":2}],"ops":null}`))
	if err != nil || loaded.Ops == nil || len(loaded.Ops) != 0 {
		t.Errorf("ops null deveria virar lista vazia: %+v, err = %v", loaded.Ops, err)
	}
}

func TestSetupRejectsBadFiles(t *testing.T) {
	valid := `{"version":1,"config":{"policy":"rr","quantum":2,"cpus":1},"processes":[{"pid":1,"name":"a","burst":3}],"ops":[]}`
	cases := map[string]struct {
		data string
		want string
	}{
		"not json":        {"isto não é json", "JSON inválido"},
		"empty":           {"", "JSON inválido"},
		"missing version": {strings.Replace(valid, `"version":1,`, "", 1), "versão"},
		"future version":  {strings.Replace(valid, `"version":1`, `"version":2`, 1), "versão 2"},
		"unknown policy":  {strings.Replace(valid, `"rr"`, `"xyz"`, 1), "política"},
		"zero quantum":    {strings.Replace(valid, `"quantum":2`, `"quantum":0`, 1), "quantum"},
		"zero burst":      {strings.Replace(valid, `"burst":3`, `"burst":0`, 1), "burst"},
		"no processes":    {strings.Replace(valid, `[{"pid":1,"name":"a","burst":3}]`, `[]`, 1), "ao menos um"},
		"op unknown pid":  {strings.Replace(valid, `"ops":[]`, `"ops":[{"tick":1,"pid":9,"kind":"kill"}]`, 1), "inexistente"},
		"op unknown kind": {strings.Replace(valid, `"ops":[]`, `"ops":[{"tick":1,"pid":1,"kind":"explode"}]`, 1), "desconhecida"},
	}
	for name, c := range cases {
		_, err := decodeSetup([]byte(c.data))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", name, err, c.want)
		}
	}
}

func TestSetupRefusesToExportInvalidModel(t *testing.T) {
	setup := sampleSetup()
	setup.Processes[0].Burst = 0
	if _, err := encodeSetup(setup); err == nil || !strings.Contains(err.Error(), "não pode ser salvo") {
		t.Errorf("err = %v", err)
	}
}

func TestSetupAcceptsFileWithByteOrderMark(t *testing.T) {
	data, err := encodeSetup(sampleSetup())
	if err != nil {
		t.Fatal(err)
	}
	withBOM := append([]byte{0xEF, 0xBB, 0xBF}, data...)
	got, err := decodeSetup(withBOM)
	if err != nil || len(got.Processes) != 3 {
		t.Errorf("arquivo com BOM deveria carregar: processos = %d, err = %v", len(got.Processes), err)
	}
}
