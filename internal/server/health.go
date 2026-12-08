package server

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const readyzTimeout = 1 * time.Second

type readinessResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

const (
	statusReady      = "ready"
	statusNotReady   = "not ready"
	checkOK          = "ok"
	checkUnavailable = "unavailable"
)

type Check struct {
	Name string
	Ping func(ctx context.Context) error
}

func healthz(c *gin.Context) {
	c.JSON(http.StatusOK, healthResponse{
		Status: "ok",
	})
}

// readyz is the readiness probe. It runs every dependency check with a short,
// shared timeout and returns 503 if any of them fails. Error details are logged,
// never returned, so the response can't leak internal addresses.
func (s *Server) readyz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), readyzTimeout)
	defer cancel()

	resp := readinessResponse{
		Status: statusReady,
		Checks: make(map[string]string, len(s.checks)),
	}
	code := http.StatusOK

	for _, check := range s.checks {
		if err := check.Ping(ctx); err != nil {
			s.logger.Warn("readiness check failed", "check", check.Name, "err", err)
			resp.Checks[check.Name] = checkUnavailable
			resp.Status = statusNotReady
			code = http.StatusServiceUnavailable
			continue
		}
		resp.Checks[check.Name] = checkOK
	}

	c.JSON(code, resp)
}

type healthResponse struct {
	Status string `json:"status"`
}
