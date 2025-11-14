package api

import (
	"github.com/asriva32/Good-Eats/cmd/auth"
	"github.com/asriva32/Good-Eats/cmd/controllers"
	"github.com/asriva32/Good-Eats/cmd/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	addr string
	db   *pgxpool.Pool
}

func NewAPIServer(addr string, db *pgxpool.Pool) *Server {
	return &Server{addr, db}
}

func (s *Server) Run() error {
	router := gin.Default()
	// Routes here
	router.POST("/api/auth", auth.AuthHandler)
	router.PUT("/api/profile/update", middleware.ProtectedHandler, controllers.UpdateProfile)
	router.POST("/api/post/create", middleware.ProtectedHandler, controllers.CreatePost)
	router.DELETE("/api/post/delete", middleware.ProtectedHandler, controllers.DeletePost)
	
	return router.Run(s.addr)
}
