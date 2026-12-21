package weatherapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type StubWeatherFetcher struct {
	response WeatherResponse
	err      error
	calls    int
	lastCity string
}

func (s *StubWeatherFetcher) GetWeather(city string) (WeatherResponse, error) {
	s.calls++
	s.lastCity = city
	return s.response, s.err
}

type StubCache struct {
	data map[string]WeatherResponse
}

func (s *StubCache) Get(_ context.Context, key string) (WeatherResponse, error) {
	val, err := s.data[key]
	if !err {
		return WeatherResponse{}, errors.New("key not found")
	}
	return val, nil
}

func (s *StubCache) Set(_ context.Context, key string, val WeatherResponse, ttl time.Duration) error {
	s.data[key] = val
	return nil
}
func TestServer(t *testing.T) {
	t.Run("GET hit on cache", func(t *testing.T) {

		want := WeatherResponse{
			Address:     "Tunisia",
			Timezone:    "Africa/Tunis",
			Description: "Clear conditions",
			CurrentConditions: CurrentConditions{
				Temp:       22.5,
				Humidity:   60,
				Conditions: "Clear",
			},
		}

		fakeCache := &StubCache{
			data: map[string]WeatherResponse{
				"tunisia": want,
			},
		}
		fetcher := &StubWeatherFetcher{response: want}
		serverFake := NewServer(fetcher, fakeCache)
		req := httptest.NewRequest(http.MethodGet, "/weather/Tunisia", nil)
		rec := httptest.NewRecorder()
		serverFake.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
		}
		if fetcher.calls != 0 {
			t.Errorf("expected cache hit to skip fetcher, got %d calls", fetcher.calls)
		}
		var got WeatherResponse
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}

	})
	t.Run("GET /health returns 200 OK", func(t *testing.T) {
		server := NewServer(&StubWeatherFetcher{}, nil)
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rec := httptest.NewRecorder()

		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("got status %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("GET /weather/{city} returns 200 and JSON weather", func(t *testing.T) {
		want := WeatherResponse{
			Address:     "Tunisia",
			Timezone:    "Africa/Tunis",
			Description: "Clear conditions",
			CurrentConditions: CurrentConditions{
				Temp:       22.5,
				Humidity:   60,
				Conditions: "Clear",
			},
		}
		fetcher := &StubWeatherFetcher{response: want}
		server := NewServer(fetcher, nil)

		req := httptest.NewRequest(http.MethodGet, "/weather/Tunisie", nil)
		rec := httptest.NewRecorder()

		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
		}
		if gotCT := rec.Header().Get("Content-Type"); gotCT != "application/json" {
			t.Errorf("got Content-Type %q, want %q", gotCT, "application/json")
		}
		if fetcher.calls != 1 || fetcher.lastCity != "Tunisie" {
			t.Errorf("got calls=%d lastCity=%q, want calls=1 lastCity=%q", fetcher.calls, fetcher.lastCity, "Tunisie")
		}

		var got WeatherResponse
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("GET /weather/ with empty city returns 400 and skips fetcher", func(t *testing.T) {
		fetcher := &StubWeatherFetcher{}
		server := NewServer(fetcher, nil)

		req := httptest.NewRequest(http.MethodGet, "/weather/", nil)
		rec := httptest.NewRecorder()

		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusBadRequest)
		}
		if fetcher.calls != 0 {
			t.Errorf("expected fetcher not to be called, got %d calls", fetcher.calls)
		}
	})

	t.Run("GET /weather/{city} returns 502 when upstream fails", func(t *testing.T) {
		fetcher := &StubWeatherFetcher{err: errors.New("upstream api down")}
		server := NewServer(fetcher, nil)

		req := httptest.NewRequest(http.MethodGet, "/weather/Tunisie", nil)
		rec := httptest.NewRecorder()

		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadGateway {
			t.Fatalf("got status %d, want %d", rec.Code, http.StatusBadGateway)
		}
		if fetcher.calls != 1 {
			t.Errorf("got %d calls, want 1", fetcher.calls)
		}
	})
}
