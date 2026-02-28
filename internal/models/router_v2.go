package models

import (
	"errors"
	"sync"
	"time"

	"github.com/Tasdid000/ai-agent-platform/internal/observability"
)

type ProviderStats struct {
	AvgLatency time.Duration
	CostScore  float64
	Healthy    bool
	Calls      int64
}

type SmartRouter struct {
	Providers []LLM
	Stats     map[string]*ProviderStats
	mu        sync.RWMutex
}

var _ LLM = (*SmartRouter)(nil)

func NewSmartRouter(providers ...LLM) *SmartRouter {
	stats := make(map[string]*ProviderStats)

	for _, p := range providers {
		stats[p.Name()] = &ProviderStats{
			AvgLatency: 0,
			CostScore:  1.0,
			Healthy:    true,
			Calls:      0,
		}
	}

	return &SmartRouter{
		Providers: providers,
		Stats:     stats,
	}
}

func (r *SmartRouter) Name() string {
	return "smart-router"
}

func (r *SmartRouter) Chat(msgs []Message) (string, error) {

	const maxAttempts = 3

	for attempt := 0; attempt < maxAttempts; attempt++ {

		var best LLM
		bestScore := float64(1<<62)

		r.mu.RLock()
		for _, p := range r.Providers {

			stat, ok := r.Stats[p.Name()]
			if !ok || !stat.Healthy {
				continue
			}

			score := stat.CostScore +
				float64(stat.AvgLatency.Milliseconds())

			if score < bestScore {
				bestScore = score
				best = p
			}
		}
		r.mu.RUnlock()

		if best == nil {
			return "", errors.New("no healthy providers available")
		}

		start := time.Now()
		resp, err := best.Chat(msgs)
		latency := time.Since(start)

		r.mu.Lock()
		stat := r.Stats[best.Name()]
		stat.Calls++

		// rolling average latency
		stat.AvgLatency =
			(stat.AvgLatency*time.Duration(stat.Calls-1) + latency) /
				time.Duration(stat.Calls)

		if err != nil {
			stat.Healthy = false
			r.mu.Unlock()
			continue
		}
		r.mu.Unlock()

		// ✅ observability metrics
		observability.Requests.
			WithLabelValues(best.Name()).
			Inc()

		return resp, nil
	}

	return "", errors.New("all providers failed after retries")
}