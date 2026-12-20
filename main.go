package main

import (
	"context"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"log"
	"net/http"
	"os"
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
	uri, dbName := os.Getenv("MONGODB_URI"), os.Getenv("MONGODB_DATABASE")
	if uri != "" || dbName != "" {
		if uri == "" || dbName == "" {
			log.Fatal("set both MONGODB_URI and MONGODB_DATABASE")
		}
		client, err := mongo.Connect(options.Client().ApplyURI(uri).SetTimeout(5 * time.Second))
		if err != nil {
			log.Fatal("invalid MongoDB configuration")
		}
		defer client.Disconnect(context.Background())
		if err := client.Ping(context.Background(), nil); err != nil {
			log.Fatal("cannot connect to MongoDB")
		}
		store := repository.NewConversationRepository(client.Database(dbName))
		controller.RegisterConversations(handler, service.NewConversationService(store))
	}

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
