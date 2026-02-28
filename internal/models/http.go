
package models

import (
    "net/http"
    "time"
)

func Client() *http.Client {
    return &http.Client{Timeout: 30 * time.Second}
}
