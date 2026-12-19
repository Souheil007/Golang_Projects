package main

import (
	"log"
	"net/http"
	"os"

	weatherapi "github.com/Souheil007/Golang_Projects/weather-api"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("warning: .env not loaded: %v", err)
	}
	weatherURL := os.Getenv("URL")
	weatherClient := weatherapi.NewWeatherClient(weatherURL)
	server := weatherapi.NewServer(weatherClient)
	log.Println("Server listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", server))

}
