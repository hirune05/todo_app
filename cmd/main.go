package main

import (
	"fmt"
	"todo-app/handler"
	"todo-app/model"
	"todo-app/repository"

	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := "root:root@tcp(mysql:3306)/todo?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("failed to connect database: %v", err))
	}

	db.AutoMigrate(&model.Todo{})

	rdb := redis.NewClient(&redis.Options{
		Addr: "redis:6379",
	})

	todoRepo := repository.NewTodoRepository(db, rdb)
	todoHandler := handler.NewTodoHandler(todoRepo)

	e := echo.New()
	e.GET("/todos", todoHandler.GetTodos)
	e.POST("/todos", todoHandler.CreateTodo)
	e.DELETE("/todos/:id", todoHandler.DeleteTodo)
	e.PUT("/todos/:id", todoHandler.UpdateTodo)
	e.Start(":8080")
}