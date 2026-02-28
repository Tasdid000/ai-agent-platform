
package planning

import "ai-agent-platform/internal/models"

func TreeOfThought(model models.LLM, prompt string, branches int) ([]string, error) {
    var results []string
    for i := 0; i < branches; i++ {
        out, err := model.Chat([]models.Message{
            {Role: "system", Content: "Think step-by-step and explore alternative reasoning paths."},
            {Role: "user", Content: prompt},
        })
        if err != nil {
            continue
        }
        results = append(results, out)
    }
    return results, nil
}
