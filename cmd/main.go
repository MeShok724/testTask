package main

import (
	"subsribe-project/internal/config"
	"subsribe-project/internal/postgres"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	dbConfig, appConfig := config.LoadConfig()
	db := postgres.InitDb(dbConfig)
	_ = db 

	// router.GET("/ping", func(c *gin.Context) {
	// 	c.JSON(200, gin.H{"message": "pong"})
	// })

	router.Run(appConfig.Host + ":" + appConfig.Port)
}