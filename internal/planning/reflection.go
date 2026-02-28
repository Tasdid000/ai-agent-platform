
package planning

import "ai-agent-platform/internal/models"

func Reflect(model models.LLM, answer string) (string, error) {
    return model.Chat([]models.Message{
        {Role: "system", Content: "Critically evaluate the following answer and improve it."},
        {Role: "user", Content: answer},
    })
}
