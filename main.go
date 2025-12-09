package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"my-go-demo/handler"
	"my-go-demo/internal/db"
	"my-go-demo/internal/middleware"
	"my-go-demo/model"
	"my-go-demo/repository"
	"my-go-demo/service"
)

func main() {
	dsn := "root:root@tcp(127.0.0.1:3306)/go_demo?charset=utf8mb4&parseTime=True&loc=Local"
	gormDB := db.Init(dsn)

	// 自动建表（可选）
	if err := gormDB.AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}

	userRepo := repository.NewUserRepository(gormDB)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc)

	authHandler := handler.NewAuthHandler()

	r := gin.New()
	r.Use(middleware.Logger(), middleware.Recover())

	//	登录不鉴权
	r.POST("/login", authHandler.Login)

	authGroup := r.Group("")
	authGroup.Use(middleware.Auth())
	{

		authGroup.GET("/user", userHandler.GetUser)
		authGroup.POST("/user/create", userHandler.CreateUser)
		authGroup.POST("/user/update", userHandler.Update)
		authGroup.GET("/user/delete", userHandler.Delete)
		authGroup.GET("/user/list", userHandler.List)
	}

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
