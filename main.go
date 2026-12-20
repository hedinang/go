package main

import (
	"log"
	"net/http"
	"time"

	"x/controller"
	"x/repository"
	"x/router"
	"x/service"
)

func main() {
	userRepository := repository.NewMemoryUserRepository()
	userService := service.NewUserService(userRepository)
	userController := controller.NewUserController(userService)
	handler := router.New(userController)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("server listening on http://localhost%s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
