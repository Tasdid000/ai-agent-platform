package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Tasdid000/ai-agent-platform/internal/config"
	"github.com/Tasdid000/ai-agent-platform/internal/models"
	"github.com/Tasdid000/ai-agent-platform/internal/observability"
	"github.com/Tasdid000/ai-agent-platform/internal/tools"
)

func main() {

	// ✅ Observability
	observability.Init()
	defer observability.Sync()
	observability.InitMetrics()

	// ✅ Initialize WASM runtime once
	tools.InitWASM(context.Background())

	cfg := config.Load()

	// ✅ Router
	router := models.NewSmartRouter(
		models.NewOpenAI(cfg.Keys["openai"]),
		models.NewGemini(cfg.Keys["gemini"]),
		models.NewDeepSeek(cfg.Keys["deepseek"]),
		models.NewQwen(cfg.Keys["qwen"]),
		models.NewGroq(cfg.Keys["groq"]),
		models.NewCerebras(cfg.Keys["cerebras"]),
		models.NewOpenRouter(cfg.Keys["openrouter"]),
		models.NewAnthropic(cfg.Keys["anthropic"]),
	)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	setupObservability(r)

	r.POST("/chat", func(c *gin.Context) {

		var req struct {
			Message string `json:"message"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest,
				gin.H{"error": err.Error()})
			return
		}

		resp, err := router.Chat([]models.Message{
			{Role: "user", Content: req.Message},
		})

		if err != nil {
			observability.Logger.Error(
				"chat failed",
			)
			c.JSON(http.StatusInternalServerError,
				gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"response": resp,
		})
	})

	// ✅ HTTP server with protections
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           r,
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		observability.Logger.Info("server started on :8080")

		if err := srv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			observability.Logger.Fatal("server failed")
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	observability.Logger.Info("shutting down server")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		observability.Logger.Error("shutdown error")
	}
}