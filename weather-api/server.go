package weatherapi

import (
	"encoding/json"
	"net/http"
	"strings"
)

type Server struct {
	Fetcher WeatherFetcher
	http.Handler
}

func NewServer(fetcher WeatherFetcher) *Server {
	s := new(Server)
	s.Fetcher = fetcher
	mux := http.NewServeMux()
	mux.HandleFunc("/weather/", s.handleGetWeather)
	mux.Handle("/health", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("hello"))
	}))
	s.Handler = mux
	return s
}

func (s *Server) handleGetWeather(w http.ResponseWriter, r *http.Request) {
	city := strings.TrimPrefix(r.URL.Path, "/weather/")
	if city == "" {
		WriteJson(w, 400, map[string]string{"error": "city is required"})
		return
	}
	weatherResponse, err := s.Fetcher.GetWeather(city)
	if err != nil {
		WriteJson(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(weatherResponse)
}

func WriteJson(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)

}
