
package planning

import "ai-agent-platform/internal/models"

type Step struct {
    Thought string
    Action  string
    Input   string
}

type Planner struct {
    Model models.LLM
}

func NewPlanner(model models.LLM) *Planner {
    return &Planner{Model: model}
}

func (p *Planner) ReAct(prompt string) ([]Step, error) {
    response, err := p.Model.Chat([]models.Message{
        {Role: "system", Content: "Use ReAct format: Thought -> Action -> Input"},
        {Role: "user", Content: prompt},
    })
    if err != nil {
        return nil, err
    }

    step := Step{
        Thought: response,
        Action:  "none",
        Input:   "",
    }

    return []Step{step}, nil
}
