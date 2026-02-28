
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/prometheus/client_golang/prometheus/promhttp"
    "ai-agent-platform/internal/observability"
)

func setupObservability(r *gin.Engine) {
    observability.Init()
    observability.InitMetrics()

    r.GET("/metrics", gin.WrapH(promhttp.Handler()))
    r.GET("/health", func(c *gin.Context) {
        c.String(200, "ok")
    })
}
