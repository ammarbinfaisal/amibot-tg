package api

import (
	"amibot-tg/server/utils"
	"os"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

type Server struct {
	router     *gin.Engine
	collection *mongo.Collection
	config     utils.Config
}

func NewServer(collection *mongo.Collection, config utils.Config) *Server {
	server := &Server{collection: collection, config: config}
	server.setupRoutes()
	return server
}

func (s *Server) setupRoutes() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	defer func() {
		s.router = r
	}()

	r.GET("/", s.pingPongHandler)
	r.POST("/login", s.loginHandler)
	r.POST("/class_schedule", s.classScheduleHandler)
}

func (s *Server) Start() error {
	port := os.Getenv("WEAROS_PORT")
	if port == "" {
		port = "3334"
	}
	return s.router.Run("0.0.0.0:" + port)
}
