package worker

import (
	"context"
	"sync"
)

type People interface {
	Initialize(ctx context.Context) error
	Deinitialize() error
}

type Peoples struct {
	people map[string]People
	mu     sync.Mutex
}

func NewPeoples() *Peoples {
	return &Peoples{people: make(map[string]People)}
}

func (p *Peoples) AddPeople(name string, people People) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.people[name] = people
}

func (p *Peoples) GetPeople(name string) People {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.people[name]
}

func (p *Peoples) RemovePeople(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.people, name)
}

func (p *Peoples) Initialize(ctx context.Context) {
	for _, people := range p.people {
		if err := people.Initialize(ctx); err != nil {
			println(err)
		}
	}
}

func (p *Peoples) Deinitialize() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, people := range p.people {
		people.Deinitialize()
	}
}
