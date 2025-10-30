package main

import (
	"context"
	"fmt"
	"github.com/joho/godotenv"
	"github.com/kiosanim/gomicro/client"
	"log"
	"os"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	swaClient := client.NewClient(os.Getenv("GOMICRO_API_URI"))
	person, err := swaClient.GetPerson(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Person Received: %s\n", person.Name)
}
