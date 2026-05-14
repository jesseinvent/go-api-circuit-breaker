package cmd

import (
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jesseinvent/rpc-circuit-breaker/internal/api"
)

func RunServer() {
	// config := configs.LoadConfigs();

	// ctx := context.Background()

	port := "5001"

	// if port == "" {
	// 	port = "5001"
	// }

	r := gin.Default()

	r.Use(gin.Logger())

	r.Use(cors.Default())

	r.GET("/", func (c *gin.Context){
		c.JSON(http.StatusOK, gin.H{
			"message": "Payment Processor.",
		})
	})

	// Register all routes
	api.RegisterRoutes(r)

	// Start server
	log.Println("Server running on: ", port)

	err := r.Run(":" + port)
	
	if err != nil {
		log.Fatal("Error starting server - ", err)
	}
}