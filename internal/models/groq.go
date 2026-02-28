
package models

import (
    "bytes"
    "encoding/json"
    "net/http"
)

type Groq struct {
    Key string
}

func NewGroq(key string) *Groq {
    return &Groq{Key: key}
}

func (m *Groq) Name() string { return "groq" }

func (m *Groq) Chat(msgs []Message) (string, error) {
    payload := map[string]any{
        "model": "llama3-70b-8192",
        "messages": msgs,
    }
    b, _ := json.Marshal(payload)

    req, _ := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewBuffer(b))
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
