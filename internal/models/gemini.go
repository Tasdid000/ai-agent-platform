
package models

import (
    "bytes"
    "encoding/json"
    "net/http"
)

type Gemini struct {
    Key string
}

func NewGemini(key string) *Gemini {
    return &Gemini{Key: key}
}

func (m *Gemini) Name() string { return "gemini" }

func (m *Gemini) Chat(msgs []Message) (string, error) {
    payload := map[string]any{
        "model": "gemini-pro",
        "messages": msgs,
    }
    b, _ := json.Marshal(payload)

    req, _ := http.NewRequest("POST", "https://generativelanguage.googleapis.com/v1beta/models/gemini-pro:generateContent", bytes.NewBuffer(b))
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
