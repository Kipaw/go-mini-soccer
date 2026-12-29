package main

import (
	"fmt"
	"time"
	"user-service/config"
	"user-service/controllers"
	"user-service/database/seeders"
	"user-service/domain/models"
	"user-service/middlewares"
	"user-service/repositories"
	"user-service/routes"
	"user-service/services"

	"github.com/didip/tollbooth"
	"github.com/didip/tollbooth/limiter"
	"github.com/gin-gonic/gin"
)

func main() {
	config.Init()

	db, err := config.InitDatabase()
	if err != nil {
		panic(err)
	}
	if err := db.AutoMigrate(&models.Role{}, &models.User{}); err != nil {
		panic(err)
	}
	seeders.NewSeederRegistry(db).Run()

	repository := repositories.NewRepositoryRegistry(db)
	service := services.NewServiceRegistry(repository)
	controller := controllers.NewControllerRegistry(service)

	lmt := tollbooth.NewLimiter(config.Config.RateLimiterMaxRequest, &limiter.ExpirableOptions{
		DefaultExpirationTTL: time.Duration(config.Config.RateLimiterTimeSecond) * time.Second,
	})

	router := gin.Default()
	router.Use(middlewares.HandlePanic(), middlewares.RateLimiter(lmt))

	routes.NewRouteRegistry(controller, router.Group("/api/v1")).Serve()

	if err := router.Run(fmt.Sprintf(":%d", config.Config.Port)); err != nil {
		panic(err)
	}
}
