
package agents

import "sync"

type Supervisor struct {
    Tasks   chan Task
    Results chan Result
    wg      sync.WaitGroup
}

func NewSupervisor() *Supervisor {
    return &Supervisor{
        Tasks:   make(chan Task, 100),
        Results: make(chan Result, 100),
    }
}

func (s *Supervisor) Submit(task Task) {
    s.Tasks <- task
}

func (s *Supervisor) Collect() []Result {
    var results []Result
    for len(s.Results) > 0 {
        results = append(results, <-s.Results)
    }
    return results
}
