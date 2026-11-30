// Package config loads and validates a YAML pipeline description.
package config

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Pipeline is a set of named stages with dependencies.
type Pipeline struct {
	Name    string            `yaml:"name"`
	Timeout Duration          `yaml:"timeout"`
	Env     map[string]string `yaml:"env"`
	Stages  []Stage           `yaml:"stages"`
}

// Stage is one unit of work.
type Stage struct {
	Name     string   `yaml:"name"`
	Run      string   `yaml:"run"`
	Needs    []string `yaml:"needs"`
	Retries  int      `yaml:"retries"`
	Parallel int      `yaml:"parallel"`
}

// Duration parses Go duration strings in YAML.
type Duration struct{ time.Duration }

// UnmarshalYAML implements yaml.Unmarshaler.
func (d *Duration) UnmarshalYAML(n *yaml.Node) error {
	v, err := time.ParseDuration(n.Value)
	if err != nil {
		return fmt.Errorf("line %d: %w", n.Line, err)
	}
	d.Duration = v
	return nil
}

// Parse decodes, defaults and validates a pipeline.
func Parse(src []byte) (*Pipeline, error) {
	var p Pipeline
	dec := yaml.NewDecoder(strings.NewReader(string(src)))
	dec.KnownFields(true)
	if err := dec.Decode(&p); err != nil {
		return nil, err
	}
	if p.Timeout.Duration == 0 {
		p.Timeout.Duration = 10 * time.Minute
	}
	for i := range p.Stages {
		if p.Stages[i].Parallel == 0 {
			p.Stages[i].Parallel = 1
		}
	}
	return &p, p.Validate()
}

// Validate checks names, references and cycles.
func (p *Pipeline) Validate() error {
	var errs []error
	if p.Name == "" {
		errs = append(errs, errors.New("name is required"))
	}
	seen := map[string]bool{}
	for _, s := range p.Stages {
		switch {
		case s.Name == "":
			errs = append(errs, errors.New("stage without a name"))
		case seen[s.Name]:
			errs = append(errs, fmt.Errorf("duplicate stage %q", s.Name))
		}
		seen[s.Name] = true
		if s.Run == "" {
			errs = append(errs, fmt.Errorf("stage %q: run is required", s.Name))
		}
		if s.Retries < 0 || s.Retries > 5 {
			errs = append(errs, fmt.Errorf("stage %q: retries must be 0-5", s.Name))
		}
		if s.Parallel < 1 || s.Parallel > 64 {
			errs = append(errs, fmt.Errorf("stage %q: parallel must be 1-64", s.Name))
		}
	}
	for _, s := range p.Stages {
		for _, n := range s.Needs {
			if !seen[n] {
				errs = append(errs, fmt.Errorf("stage %q needs unknown stage %q", s.Name, n))
			}
		}
	}
	if len(errs) == 0 {
		if _, err := p.Order(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Order returns stages grouped into waves that can run concurrently.
func (p *Pipeline) Order() ([][]string, error) {
	needs := map[string][]string{}
	for _, s := range p.Stages {
		needs[s.Name] = s.Needs
	}
	done := map[string]bool{}
	var waves [][]string
	for len(done) < len(needs) {
		var wave []string
		for name, ns := range needs {
			if done[name] {
				continue
			}
			ready := true
			for _, n := range ns {
				if !done[n] {
					ready = false
					break
				}
			}
			if ready {
				wave = append(wave, name)
			}
		}
		if len(wave) == 0 {
			return nil, errors.New("dependency cycle")
		}
		sort.Strings(wave)
		for _, n := range wave {
			done[n] = true
		}
		waves = append(waves, wave)
	}
	return waves, nil
}
