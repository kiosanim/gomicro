package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"github.com/kiosanim/gomicro/api"
	"github.com/kiosanim/gomicro/decorators"
	"github.com/kiosanim/gomicro/internal/pb"
	"github.com/kiosanim/gomicro/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
	"os"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	service := services.NewSwaService(os.Getenv("SWA_API_URI"))
	service = decorators.NewLoggingService(service)

	grpcService := api.NewSwaGrpcAPI(service)
	grpcServer := grpc.NewServer()
	pb.RegisterSwaGrpcServer(grpcServer, grpcService)

	if os.Getenv("ENV") != "production" {
		reflection.Register(grpcServer)
	}

	listener, err := net.Listen("tcp", ":"+os.Getenv("GRPC_PORT"))
	if err != nil {
		panic(err)
	}
	fmt.Println("GRPC Server Listening on port:", os.Getenv("GRPC_PORT"))
	err = grpcServer.Serve(listener)
	if err != nil {
		panic(err)
	}
}
