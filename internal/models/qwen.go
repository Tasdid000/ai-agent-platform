
package models

import (
    "bytes"
    "encoding/json"
    "net/http"
)

type Qwen struct {
    Key string
}

func NewQwen(key string) *Qwen {
    return &Qwen{Key: key}
}

func (m *Qwen) Name() string { return "qwen" }

func (m *Qwen) Chat(msgs []Message) (string, error) {
    payload := map[string]any{
        "model": "qwen-turbo",
        "messages": msgs,
    }
    b, _ := json.Marshal(payload)

    req, _ := http.NewRequest("POST", "https://dashscope.aliyuncs.com/api/v1/services/aigc/text-generation/generation", bytes.NewBuffer(b))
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
