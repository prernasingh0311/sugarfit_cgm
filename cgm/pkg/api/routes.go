package api

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	router.Use(gin.Recovery())
	router.Use(gin.Logger())
	router.Use(corsMiddleware())

	handler := NewHandler()

	api := router.Group("/api/v1")
	{
		api.GET("/health", handler.Health)
		api.POST("/predict", handler.Predict)
		api.POST("/train", handler.Train)
		api.POST("/generate", handler.GenerateSyntheticData)
	}

	router.GET("/", func(c *gin.Context) {
		c.Redirect(301, "/api/v1/health")
	})

	router.POST("/predict", handler.Predict)

	return router
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
