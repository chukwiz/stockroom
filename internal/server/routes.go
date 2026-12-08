package server

func (s *Server) registerRoutes() {
	s.router.GET("/healthz", healthz)
	s.router.GET("/readyz", s.readyz)
}
