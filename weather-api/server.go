package weatherapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	Fetcher WeatherFetcher
	Cache   Cache
	http.Handler
}

func NewServer(fetcher WeatherFetcher, cache Cache) *Server {
	s := new(Server) // identical to s:= &Server{}
	s.Fetcher = fetcher
	s.Cache = cache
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
	cacheKey := strings.ToLower(strings.TrimSpace(city))
	if s.Cache != nil {
		if cached, err := s.Cache.Get(r.Context(), cacheKey); err == nil {
			WriteJson(w, http.StatusOK, cached)
			return
		}
	}

	weatherResponse, err := s.Fetcher.GetWeather(city)
	if err != nil {
		WriteJson(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	if s.Cache != nil {
		s.Cache.Set(r.Context(), cacheKey, weatherResponse, 12*time.Hour)
	}
	WriteJson(w, http.StatusOK, weatherResponse)
	return
}

func WriteJson(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)

}
