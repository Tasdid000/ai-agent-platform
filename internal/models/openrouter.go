
package models

import (
    "bytes"
    "encoding/json"
    "net/http"
)

type Openrouter struct {
    Key string
}

func NewOpenrouter(key string) *Openrouter {
    return &Openrouter{Key: key}
}

func (m *Openrouter) Name() string { return "openrouter" }

func (m *Openrouter) Chat(msgs []Message) (string, error) {
    payload := map[string]any{
        "model": "openai/gpt-4o-mini",
        "messages": msgs,
    }
    b, _ := json.Marshal(payload)

    req, _ := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(b))
    req.Header.Set("Authorization", "Bearer "+m.Key)
    req.Header.Set("Content-Type", "application/json")

    resp, err := Client().Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    var out map[string]any
    json.NewDecoder(resp.Body).Decode(&out)

    // NOTE: Provider-specific parsing may be needed
    if c, ok := out["choices"].([]any); ok && len(c) > 0 {
        return c[0].(map[string]any)["message"].(map[string]any)["content"].(string), nil
    }
    return "", nil
}
