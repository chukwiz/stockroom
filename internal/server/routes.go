package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) registerRoutes() {
	s.router.GET("/healthz", healthz)
}

func healthz(c *gin.Context) {
	c.JSON(http.StatusOK, healthResponse{
		Status: "ok",
	})
}
