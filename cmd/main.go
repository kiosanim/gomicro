package main

import (
	"github.com/joho/godotenv"
	"github.com/kiosanim/gomicro/api"
	"github.com/kiosanim/gomicro/decorators"
	"github.com/kiosanim/gomicro/services"
	"log"
	"os"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	serverListenAddress := ":" + os.Getenv("PORT")
	service := services.NewSwaService(os.Getenv("SWA_API_URI"))
	service = decorators.NewLoggingService(service)

	apiServer := api.NewAPIServer(service)
	log.Println("Server listening on " + serverListenAddress)
	log.Fatal(apiServer.StartServer(serverListenAddress))
}
