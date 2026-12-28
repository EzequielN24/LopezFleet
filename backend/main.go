package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"transporte-lopez/backend/internal/database"
)

func main() {
	if os.Getenv("DB_HOST") != "" {
		if _, err := database.Connect(database.ConfigFromEnv()); err != nil {
			log.Fatalf("error conectando a PostgreSQL: %v", err)
		}
		log.Println("conexión a PostgreSQL establecida")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router := newRouter()
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("error iniciando el servidor HTTP: %v", err)
	}
}

// newRouter configura las rutas base del servidor HTTP.
func newRouter() *gin.Engine {
	router := gin.Default()
	router.GET("/health", handleHealth)

	return router
}

func handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
