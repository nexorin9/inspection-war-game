package server

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

// Server represents the web server
type Server struct {
	engine *gin.Engine
	port   string
}

// NewServer creates a new web server (package-level constructor)
func NewServer() *Server {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()

	// Apply middleware
	engine.Use(gin.Recovery())
	engine.Use(loggerMiddleware())
	engine.Use(corsMiddleware())

	// Serve static files from web/ directory
	engine.Static("/static", "./web")

	// Catch-all route to serve index.html for the root path
	engine.GET("/", func(c *gin.Context) {
		c.File("./web/index.html")
	})

	// Register routes
	registerRoutes(engine)

	return &Server{
		engine: engine,
		port:   "8080",
	}
}

// NewServerWithPort creates a new web server with specific port
func NewServerWithPort(port string) *Server {
	srv := NewServer()
	srv.port = port
	return srv
}

// Start starts the web server
func (s *Server) Start() error {
	addr := fmt.Sprintf(":%s", s.port)
	log.Printf("Starting server on port %s...", s.port)
	return s.engine.Run(addr)
}
