package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"sofinal/simulator"
)

const (
	setupVersion  = 1
	maxSetupBytes = 1 << 20
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

type SimSetup struct {
	Version   int            `json:"version"`
	Config    SimConfig      `json:"config"`
	Processes []ProcessInput `json:"processes"`
	Ops       []SimOp        `json:"ops"`
}

type ImportResult struct {
	Path  string   `json:"path"`
	Setup SimSetup `json:"setup"`
}

func toOps(ops []SimOp) []simulator.Op {
	out := make([]simulator.Op, 0, len(ops))
	for _, o := range ops {
		out = append(out, simulator.Op{Tick: o.Tick, PID: o.PID, Kind: simulator.OpKind(o.Kind), Value: o.Value})
	}
	return out
}

func validateSetup(s SimSetup) error {
	_, err := simulator.RunConfig(buildProcesses(s.Processes), toConfig(s.Config), toOps(s.Ops))
	return err
}

func encodeSetup(s SimSetup) ([]byte, error) {
	s.Version = setupVersion
	if s.Processes == nil {
		s.Processes = []ProcessInput{}
	}
	if s.Ops == nil {
		s.Ops = []SimOp{}
	}
	if err := validateSetup(s); err != nil {
		return nil, fmt.Errorf("o modelo atual não pode ser salvo: %w", err)
	}
	return json.MarshalIndent(s, "", "  ")
}

func decodeSetup(data []byte) (SimSetup, error) {
	var s SimSetup
	data = bytes.TrimPrefix(data, utf8BOM)
	if err := json.Unmarshal(data, &s); err != nil {
		return SimSetup{}, errors.New("o arquivo não é um modelo de simulação válido (JSON inválido)")
	}
	if s.Version != setupVersion {
		return SimSetup{}, fmt.Errorf("versão %d do modelo não é suportada (esperado %d)", s.Version, setupVersion)
	}
	if s.Processes == nil {
		s.Processes = []ProcessInput{}
	}
	if s.Ops == nil {
		s.Ops = []SimOp{}
	}
	if err := validateSetup(s); err != nil {
		return SimSetup{}, fmt.Errorf("o modelo do arquivo é inválido: %w", err)
	}
	return s, nil
}

var setupFilters = []runtime.FileFilter{{DisplayName: "Modelo de simulação (*.json)", Pattern: "*.json"}}

func (a *App) ExportSetup(setup SimSetup) (string, error) {
	data, err := encodeSetup(setup)
	if err != nil {
		return "", err
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Exportar modelo",
		DefaultFilename: "modelo-escalonamento.json",
		Filters:         setupFilters,
	})
	if err != nil || path == "" {
		return "", err
	}
	if !strings.HasSuffix(strings.ToLower(path), ".json") {
		path += ".json"
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func (a *App) ImportSetup() (ImportResult, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Importar modelo",
		Filters: setupFilters,
	})
	if err != nil || path == "" {
		return ImportResult{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return ImportResult{}, err
	}
	if info.Size() > maxSetupBytes {
		return ImportResult{}, errors.New("o arquivo é grande demais para ser um modelo de simulação")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ImportResult{}, err
	}
	setup, err := decodeSetup(data)
	if err != nil {
		return ImportResult{}, err
	}
	return ImportResult{Path: path, Setup: setup}, nil
}
