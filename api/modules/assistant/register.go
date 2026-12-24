package assistant

import (
	"cmp"
	"errors"
	"net/http"
	"os"
	"strconv"
	"time"

	"api/modules/facilities"

	"github.com/doug-martin/goqu/v9"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"gitlab.com/Norvet/nvtlog"
)

func Register(app *fiber.App, db *goqu.Database) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		nvtlog.Warn(nil, errors.New("assistant: GEMINI_API_KEY is not set"))
	}
	model := cmp.Or(os.Getenv("GEMINI_MODEL"), defaultModel)
	timeout := time.Duration(envInt("GEMINI_TIMEOUT_SECONDS", 30)) * time.Second

	repository := newRepository(geminiURL+model+":generateContent", apiKey, &http.Client{Timeout: timeout})
	service := newService(repository, facilities.NewAPI(db))
	handler := newHandler(service)

	// Routing
	assistant := app.Group("/assistant")

	assistant.Post("/chat", limiter.New(limiter.Config{
		Max:        envInt("GEMINI_RATE_LIMIT", 10),
		Expiration: time.Minute,
	}), handler.chat)
}

func envInt(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value <= 0 {
		return fallback
	}

	return value
}
