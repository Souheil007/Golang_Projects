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
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}
	var cache weatherapi.Cache
	if redisCache, err := weatherapi.NewRedisCache(redisURL); err != nil {
		log.Printf("warning: cache disabled: %v", err)
	} else {
		defer redisCache.Close()
		cache = redisCache
	}
	weatherClient := weatherapi.NewWeatherClient(weatherURL)

	server := weatherapi.NewServer(weatherClient, cache)
	log.Println("Server listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", server))

}
