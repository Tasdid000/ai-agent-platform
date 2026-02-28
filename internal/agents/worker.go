
package agents

import "ai-agent-platform/internal/models"

type Worker struct {
    ID    string
    Model models.LLM
}

func NewWorker(id string, model models.LLM) *Worker {
    return &Worker{ID: id, Model: model}
}

func (w *Worker) Start(tasks <-chan Task, results chan<- Result) {
    go func() {
        for task := range tasks {
            out, _ := w.Model.Chat([]models.Message{
                {Role: "user", Content: task.Payload},
            })
            results <- Result{TaskID: task.ID, Output: out}
        }
    }()
}
