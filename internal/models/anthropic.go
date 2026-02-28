
package models

import (
    "bytes"
    "encoding/json"
    "net/http"
)

type Anthropic struct {
    Key string
}

func NewAnthropic(key string) *Anthropic {
    return &Anthropic{Key: key}
}

func (m *Anthropic) Name() string { return "anthropic" }

func (m *Anthropic) Chat(msgs []Message) (string, error) {
    payload := map[string]any{
        "model": "claude-3-sonnet",
        "messages": msgs,
    }
    b, _ := json.Marshal(payload)

    req, _ := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(b))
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
